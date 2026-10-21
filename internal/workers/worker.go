package workers

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/Aguiiiar/vodly/internal/database"
	"github.com/Aguiiiar/vodly/internal/domain"
	"github.com/Aguiiiar/vodly/internal/services"
)

type Worker struct {
	Store  *database.Store
	Dir    string
	mu     sync.Mutex
	cancel context.CancelFunc
	active string
}

func (w *Worker) Cancel(id string) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	j, err := w.Store.Job(id)
	if err != nil {
		return err
	}
	if j.Status != "running" && j.Status != "queued" {
		return fmt.Errorf("Este processamento já terminou.")
	}
	if err = w.Store.Transition(id, j.Status, "cancelled", ""); err != nil {
		return err
	}
	if w.active == id && w.cancel != nil {
		w.cancel()
	}
	return nil
}

func (w *Worker) Retry(id string) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.active == id {
		return fmt.Errorf("Aguarde o cancelamento terminar antes de tentar novamente.")
	}
	j, err := w.Store.Job(id)
	if err != nil {
		return fmt.Errorf("Processamento não encontrado.")
	}
	if j.Status != "failed" && j.Status != "cancelled" {
		return fmt.Errorf("Apenas trabalhos encerrados sem sucesso podem ser reiniciados.")
	}
	return w.Store.Transition(id, j.Status, "queued", "")
}

func (w *Worker) Run(ctx context.Context) {
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		w.mu.Lock()
		j, err := w.Store.Claim()
		if err != nil {
			w.mu.Unlock()
			if !errors.Is(err, sql.ErrNoRows) {
				slog.Error("claim job", "error", err)
			}
			continue
		}
		jobctx, cancel := context.WithTimeout(ctx, 6*time.Hour)
		w.active = j.ID
		w.cancel = cancel
		w.mu.Unlock()
		slog.Info("job started", "job_id", j.ID, "kind", j.Kind)
		started := time.Now()
		video, err := w.process(jobctx, j)
		// Cancellation and successful completion are serialized. An import and its
		// completed job are committed together, avoiding orphaned library entries.
		w.mu.Lock()
		current, readErr := w.Store.Job(j.ID)
		if readErr == nil && current.Status == "running" {
			if err == nil {
				err = jobctx.Err()
			}
			if err == nil {
				if j.Kind == "export" {
					err = os.Rename(w.exportPath(j.ID, true), w.exportPath(j.ID, false))
				}
				if err == nil {
					err = w.Store.Complete(j.ID, video)
				}
			}
			if err != nil {
				message := "Não foi possível concluir o processamento. Tente novamente."
				if ctx.Err() != nil {
					message = "Aplicação encerrada. Tente novamente para reiniciar."
				} else if jobctx.Err() != nil {
					message = "O tempo limite de processamento foi atingido. Tente um vídeo menor."
				} else {
					message = err.Error()
				}
				if updateErr := w.Store.Transition(j.ID, "running", "failed", message); updateErr != nil {
					slog.Error("persist failure", "job_id", j.ID, "error", updateErr)
				}
			} else if j.Kind == "import" {
				// Original uploads are retained until the library entry is durable.
				os.Remove(filepath.Join(w.Dir, "uploads", j.ID+".mp4"))
				os.Remove(filepath.Join(w.Dir, "media", j.ID, "source.mp4"))
			}
		}
		if readErr != nil {
			slog.Error("read job state", "job_id", j.ID, "error", readErr)
		}
		cancel()
		w.active = ""
		w.cancel = nil
		w.mu.Unlock()
		os.Remove(w.exportPath(j.ID, true))
		finished, _ := w.Store.Job(j.ID)
		slog.Info("job finished", "job_id", j.ID, "status", finished.Status, "elapsed", time.Since(started))
	}
}

func (w *Worker) exportPath(id string, partial bool) string {
	suffix := ".mp4"
	if partial {
		suffix = ".partial.mp4"
	}
	return filepath.Join(w.Dir, "exports", id+suffix)
}

func (w *Worker) progress(id string) func(int) {
	return func(p int) {
		if _, err := w.Store.Exec("UPDATE jobs SET progress=? WHERE id=? AND status='running'", max(0, min(99, p)), id); err != nil {
			slog.Error("persist progress", "job_id", id, "error", err)
		}
	}
}

func (w *Worker) process(ctx context.Context, j domain.Job) (*domain.Video, error) {
	if j.Kind == "export" {
		v, err := w.Store.Video(j.VideoID)
		if err != nil {
			return nil, fmt.Errorf("Vídeo de origem não encontrado.")
		}
		if err = domain.ValidateClip(j.Start, j.End, v.Duration); err != nil {
			return nil, err
		}
		err = services.Export(ctx, filepath.Join(w.Dir, v.Path), w.exportPath(j.ID, true), j.Format, j.Start, j.End, w.progress(j.ID))
		return nil, err
	}
	dir := filepath.Join(w.Dir, "media", j.ID)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, fmt.Errorf("Não foi possível criar a pasta do vídeo.")
	}
	path := filepath.Join(w.Dir, "uploads", j.ID+".mp4")
	title, source := j.Title, "Arquivo local"
	if j.URL != "" {
		_, s, err := domain.Source(j.URL)
		if err != nil {
			return nil, err
		}
		source = s
		cmd := services.Command(ctx, "yt-dlp", "--ignore-config", "--no-cache-dir", "--no-playlist", "--no-warnings", "--no-progress", "--socket-timeout", "20", "--retries", "2", "--max-filesize", "10G", "--match-filter", "!is_live & !is_upcoming", "-f", "bv*[height<=1080][ext=mp4]+ba[ext=m4a]/b[ext=mp4]", "--merge-output-format", "mp4", "--write-info-json", "-o", filepath.Join(dir, "source.%(ext)s"), "--", j.URL)
		if err = cmd.Run(); err != nil {
			return nil, fmt.Errorf("Não foi possível importar. Verifique yt-dlp, FFmpeg, sua conexão e se o vídeo é público e já foi encerrado.")
		}
		path = filepath.Join(dir, "source.mp4")
		infoPath := filepath.Join(dir, "source.info.json")
		if b, err := os.ReadFile(infoPath); err == nil {
			var info struct{ Title string }
			if json.Unmarshal(b, &info) == nil && strings.TrimSpace(info.Title) != "" {
				title = info.Title
			}
		}
		os.Remove(infoPath)
	}
	duration, err := services.Probe(ctx, path)
	if err != nil {
		return nil, err
	}
	dest := filepath.Join(dir, "video.mp4")
	// Normalize to H.264/AAC so uploaded MOV/MKV/WebM also play in the browser.
	if err = services.Export(ctx, path, dest, "original", 0, duration, w.progress(j.ID)); err != nil {
		os.Remove(dest)
		return nil, err
	}
	thumbctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	if err = services.Thumbnail(thumbctx, dest, filepath.Join(dir, "cover.jpg")); err != nil {
		slog.Warn("thumbnail unavailable", "job_id", j.ID)
	}
	cancel()
	return &domain.Video{ID: j.ID, Title: title, Source: source, Path: filepath.Join("media", j.ID, "video.mp4"), Duration: duration}, nil
}
