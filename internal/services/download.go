package services

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/Aguiiiar/vodly/internal/domain"
)

const downloadTemplate = `download:vodly-progress:{"status":%(progress.status)j,"downloaded":%(progress.downloaded_bytes)j,"total":%(progress.total_bytes)j,"estimated":%(progress.total_bytes_estimate)j,"speed":%(progress.speed)j,"eta":%(progress.eta)j,"fragment":%(progress.fragment_index)j,"fragments":%(progress.fragment_count)j}`

// ParseDownloadEvent accepts only explicitly whitelisted fields. File names, signed
// CDN URLs and arbitrary diagnostic output never reach the database or browser.
func ParseDownloadEvent(line string) (domain.JobProgress, bool) {
	p := domain.JobProgress{ETA: -1}
	switch {
	case strings.HasPrefix(line, "vodly-meta:"):
		var v struct{ Title string }
		if json.Unmarshal([]byte(strings.TrimPrefix(line, "vodly-meta:")), &v) != nil {
			return p, false
		}
		p.Stage = "consulting"
		title := []rune(v.Title)
		if len(title) > 300 {
			title = title[:300]
		}
		p.Title = string(title)
		return p, true
	case strings.HasPrefix(line, "vodly-post:"):
		p.Stage = "merging"
		return p, true
	case !strings.HasPrefix(line, "vodly-progress:"):
		return p, false
	}
	var data map[string]json.RawMessage
	if json.Unmarshal([]byte(strings.TrimPrefix(line, "vodly-progress:")), &data) != nil {
		return p, false
	}
	number := func(key string) (float64, bool) {
		b := data[key]
		if len(b) == 0 || bytes.Equal(b, []byte("null")) {
			return 0, false
		}
		var n float64
		if json.Unmarshal(b, &n) != nil || math.IsNaN(n) || math.IsInf(n, 0) || n < 0 || n >= float64(math.MaxInt64) {
			return 0, false
		}
		return n, true
	}
	get := func(key string) float64 { v, _ := number(key); return v }
	p.Stage = "downloading"
	p.Downloaded = int64(get("downloaded"))
	p.Total = int64(get("total"))
	p.Speed = get("speed")
	p.Fragment = int(get("fragment"))
	p.Fragments = int(get("fragments"))
	if p.Total == 0 {
		p.Total = int64(get("estimated"))
		p.TotalEstimated = p.Total > 0
	}
	if eta, known := number("eta"); known {
		p.ETA = int64(eta)
	}
	switch {
	case p.Total > 0 && !p.TotalEstimated:
		p.ProgressKnown = true
		p.Progress = int(float64(p.Downloaded) / float64(p.Total) * 100)
	case p.Fragments > 0:
		p.ProgressKnown = true
		p.Progress = int(float64(p.Fragment) / float64(p.Fragments) * 100)
	case p.Total > 0:
		p.ProgressKnown = true
		p.Progress = int(float64(p.Downloaded) / float64(p.Total) * 100)
	}
	var status string
	json.Unmarshal(data["status"], &status)
	if status == "finished" {
		p.ProgressKnown = true
		p.Progress = 100
		p.Speed = 0
		p.ETA = 0
	}
	p.Progress = max(0, min(100, p.Progress))
	return p, true
}

func Download(ctx context.Context, url, dir string, report func(domain.JobProgress)) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	args := []string{"--ignore-config", "--no-cache-dir", "--no-playlist", "--no-warnings", "--no-simulate", "--output-na-placeholder", "null", "--fixup", "never", "--progress", "--newline", "--progress-delta", "1", "--socket-timeout", "20", "--retries", "2", "--fragment-retries", "3", "--abort-on-unavailable-fragments", "--concurrent-fragments", "4", "--continue", "--max-filesize", "32G", "--match-filter", "!is_live & !is_upcoming", "-f", "bv*[height<=1080][ext=mp4]+ba[ext=m4a]/b[height<=1080][ext=mp4]", "--merge-output-format", "mp4", "--progress-template", downloadTemplate, "--progress-template", `postprocess:vodly-post:{"status":%(progress.status)j}`, "--print", `before_dl:vodly-meta:{"title":%(title)j}`, "-o", filepath.Join(dir, "source.%(ext)s"), "--", url}
	cmd := Command(ctx, "yt-dlp", args...)
	cmd.Env = append(os.Environ(), "PYTHONUNBUFFERED=1")
	reader, writer := io.Pipe()
	defer reader.Close()
	cmd.Stdout = writer
	cmd.Stderr = writer
	done := make(chan error, 1)
	go func() { err := cmd.Run(); writer.Close(); done <- err }()
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 8192), 256<<10)
	limitExceeded := false
	failure := "Não foi possível baixar o vídeo. Verifique a conexão e tente novamente."
	for scanner.Scan() {
		line := scanner.Text()
		if p, ok := ParseDownloadEvent(line); ok {
			if p.Downloaded > 32<<30 || (p.Total > 32<<30 && !p.TotalEstimated) {
				limitExceeded = true
				cancel()
			}
			report(p)
			continue
		}
		// Classify locally; never return the raw stderr, which may contain signed URLs.
		lower := strings.ToLower(line)
		switch {
		case strings.Contains(lower, "login") || strings.Contains(lower, "sign in") || strings.Contains(lower, "private video") || strings.Contains(lower, "subscriber"):
			failure = "Este vídeo exige autenticação ou assinatura. Esta versão importa apenas vídeos públicos."
		case strings.Contains(lower, "403") || strings.Contains(lower, "forbidden"):
			failure = "A plataforma recusou o download (403). O vídeo pode estar restrito ou o yt-dlp precisar de atualização."
		case strings.Contains(lower, "404") || strings.Contains(lower, "not available") || strings.Contains(lower, "does not exist"):
			failure = "O vídeo não está disponível na plataforma. Confira se o VOD ainda existe e está público."
		case strings.Contains(lower, "max-filesize") || strings.Contains(lower, "larger than"):
			failure = "O vídeo ultrapassa o limite de 32 GB para importação."
		case strings.Contains(lower, "timed out") || strings.Contains(lower, "connection") || strings.Contains(lower, "resolve"):
			failure = "A conexão com a plataforma foi interrompida. Tente novamente para aproveitar os fragmentos já baixados."
		}
	}
	if scanner.Err() != nil {
		cancel()
		reader.Close()
	}
	err := <-done
	if limitExceeded {
		return fmt.Errorf("O vídeo ultrapassa o limite de 32 GB para importação. Os fragmentos baixados foram preservados.")
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if errors.Is(err, exec.ErrNotFound) {
		return fmt.Errorf("yt-dlp não está disponível. Confira as ferramentas em Configurações.")
	}
	if err != nil {
		return fmt.Errorf("%s", failure)
	}
	if _, err = os.Stat(filepath.Join(dir, "source.mp4")); err != nil {
		return fmt.Errorf("A plataforma não disponibilizou um vídeo compatível. Confirme que a transmissão já foi encerrada.")
	}
	return nil
}
