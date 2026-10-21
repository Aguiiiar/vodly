package server

import (
	"context"
	"crypto/rand"
	"github.com/Aguiiiar/vodly/internal/database"
	"github.com/Aguiiiar/vodly/internal/domain"
	"github.com/Aguiiiar/vodly/internal/services"
	"github.com/Aguiiiar/vodly/internal/workers"
	"github.com/Aguiiiar/vodly/web/assets"
	"github.com/Aguiiiar/vodly/web/pages"
	"github.com/a-h/templ"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Server struct {
	DB     *database.Store
	Worker *workers.Worker
	Dir    string
}

func ID() string { return rand.Text() }
func (s *Server) Handler() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Use(security)
	r.Use(http.NewCrossOriginProtection().Handler)
	r.Handle("/assets/*", http.StripPrefix("/assets/", http.FileServerFS(assets.Files)))
	r.Get("/", s.library)
	r.Get("/library", s.library)
	r.Get("/import", func(w http.ResponseWriter, r *http.Request) { render(w, r, pages.Import("")) })
	r.Post("/import/url", s.importURL)
	r.Post("/import/file", s.importFile)
	r.Get("/videos/{id}", s.editor)
	r.Get("/videos/{id}/media", s.media)
	r.Get("/videos/{id}/cover", s.cover)
	r.Post("/videos/{id}/export", s.export)
	r.Get("/jobs", s.jobs)
	r.Get("/jobs/fragment", s.jobFragment)
	r.Post("/jobs/{id}/cancel", s.cancel)
	r.Post("/jobs/{id}/retry", s.retry)
	r.Get("/jobs/{id}/download", s.download)
	r.Get("/analysis", func(w http.ResponseWriter, r *http.Request) { render(w, r, pages.Analysis()) })
	r.Get("/settings", func(w http.ResponseWriter, r *http.Request) { render(w, r, pages.Settings(services.Tools())) })
	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		if s.DB.PingContext(r.Context()) != nil {
			http.Error(w, "unavailable", 503)
			return
		}
		io.WriteString(w, "ok")
	})
	return r
}
func security(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if h, _, e := net.SplitHostPort(host); e == nil {
			host = h
		}
		if host != "localhost" && host != "127.0.0.1" && host != "::1" {
			http.Error(w, "Acesso disponível apenas pelo endereço local.", 403)
			return
		}
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; media-src 'self' blob:; object-src 'none'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		if r.Method == "POST" {
			r.Body = http.MaxBytesReader(w, r.Body, 512<<20)
		}
		next.ServeHTTP(w, r)
	})
}
func render(w http.ResponseWriter, r *http.Request, c templ.Component) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if e := c.Render(r.Context(), w); e != nil {
		slog.Error("render failed", "error", e)
	}
}
func fail(w http.ResponseWriter, r *http.Request, msg string) {
	if r.Header.Get("HX-Request") == "true" {
		render(w, r, pages.Notice(msg))
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(400)
	render(w, r, pages.Error(msg))
}
func redirect(w http.ResponseWriter, r *http.Request, url string) {
	if r.Header.Get("HX-Request") == "true" {
		w.Header().Set("HX-Redirect", url)
		w.WriteHeader(200)
		return
	}
	http.Redirect(w, r, url, http.StatusSeeOther)
}
func (s *Server) library(w http.ResponseWriter, r *http.Request) {
	q, source := r.URL.Query().Get("q"), r.URL.Query().Get("source")
	vs, e := s.DB.Videos(q, source)
	if e != nil {
		http.Error(w, "Falha ao abrir a biblioteca.", 500)
		return
	}
	jobs, e := s.DB.Jobs()
	if e != nil {
		http.Error(w, "Falha ao abrir a fila.", 500)
		return
	}
	if r.Header.Get("HX-Request") == "true" && r.Header.Get("HX-History-Restore-Request") != "true" {
		render(w, r, pages.LibraryContent(vs, jobs, q, source))
		return
	}
	render(w, r, pages.Library(vs, jobs, q, source))
}
func (s *Server) importURL(w http.ResponseWriter, r *http.Request) {
	u, source, e := domain.Source(r.FormValue("url"))
	if e != nil {
		fail(w, r, e.Error())
		return
	}
	for _, tool := range services.Tools() {
		if (tool.Name == "yt-dlp" || tool.Name == "ffmpeg" || tool.Name == "ffprobe") && !tool.Available {
			fail(w, r, "A importação por link precisa de yt-dlp, FFmpeg e FFprobe. Confira o diagnóstico em Configurações.")
			return
		}
	}
	id := ID()
	e = s.DB.AddJob(domain.Job{ID: id, Kind: "import", Title: "Vídeo do " + source, URL: u, Format: "original"})
	if e != nil {
		fail(w, r, "Não foi possível iniciar a importação.")
		return
	}
	redirect(w, r, "/jobs")
}
func (s *Server) importFile(w http.ResponseWriter, r *http.Request) {
	e := r.ParseMultipartForm(8 << 20)
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	if e != nil {
		fail(w, r, "O envio não foi concluído. Limite de 512 MB por arquivo.")
		return
	}
	f, h, e := r.FormFile("video")
	if e != nil {
		fail(w, r, "Selecione um arquivo de vídeo.")
		return
	}
	defer f.Close()
	ext := strings.ToLower(filepath.Ext(h.Filename))
	if ext != ".mp4" && ext != ".mov" && ext != ".mkv" && ext != ".webm" {
		fail(w, r, "Use MP4, MOV, MKV ou WebM.")
		return
	}
	id := ID()
	p := filepath.Join(s.Dir, "uploads", id+".mp4")
	out, e := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		fail(w, r, "Não foi possível salvar o arquivo.")
		return
	}
	_, e = io.Copy(out, f)
	closeErr := out.Close()
	if e != nil || closeErr != nil {
		os.Remove(p)
		fail(w, r, "Falha ao salvar o envio. Tente novamente.")
		return
	}
	base := filepath.Base(h.Filename)
	title := strings.TrimSuffix(base, filepath.Ext(base))
	if len([]rune(title)) > 200 {
		title = string([]rune(title)[:200])
	}
	e = s.DB.AddJob(domain.Job{ID: id, Kind: "import", Title: title, Format: "original"})
	if e != nil {
		os.Remove(p)
		fail(w, r, "Não foi possível adicionar à fila.")
		return
	}
	redirect(w, r, "/jobs")
}
func (s *Server) editor(w http.ResponseWriter, r *http.Request) {
	v, e := s.DB.Video(chi.URLParam(r, "id"))
	if e != nil {
		http.NotFound(w, r)
		return
	}
	render(w, r, pages.Editor(v))
}
func (s *Server) media(w http.ResponseWriter, r *http.Request) {
	v, e := s.DB.Video(chi.URLParam(r, "id"))
	if e != nil {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, filepath.Join(s.Dir, v.Path))
}
func (s *Server) cover(w http.ResponseWriter, r *http.Request) {
	v, e := s.DB.Video(chi.URLParam(r, "id"))
	if e != nil {
		http.NotFound(w, r)
		return
	}
	p := filepath.Join(s.Dir, "media", v.ID, "cover.jpg")
	if _, e = os.Stat(p); e != nil {
		http.Redirect(w, r, "/assets/brand/placeholder.svg", 302)
		return
	}
	http.ServeFile(w, r, p)
}
func (s *Server) export(w http.ResponseWriter, r *http.Request) {
	v, e := s.DB.Video(chi.URLParam(r, "id"))
	if e != nil {
		http.NotFound(w, r)
		return
	}
	start, e1 := strconv.ParseFloat(r.FormValue("start"), 64)
	end, e2 := strconv.ParseFloat(r.FormValue("end"), 64)
	if e1 != nil || e2 != nil {
		fail(w, r, "Informe os tempos em segundos.")
		return
	}
	if e = domain.ValidateClip(start, end, v.Duration); e != nil {
		fail(w, r, e.Error())
		return
	}
	format := r.FormValue("format")
	if format != "original" && format != "vertical" && format != "square" {
		fail(w, r, "Escolha um formato válido.")
		return
	}
	e = s.DB.AddJob(domain.Job{ID: ID(), VideoID: v.ID, Kind: "export", Title: v.Title, Start: start, End: end, Format: format})
	if e != nil {
		fail(w, r, "Não foi possível criar a exportação.")
		return
	}
	redirect(w, r, "/jobs")
}
func (s *Server) jobs(w http.ResponseWriter, r *http.Request) {
	j, e := s.DB.Jobs()
	if e != nil {
		http.Error(w, "Falha ao abrir a fila.", 500)
		return
	}
	render(w, r, pages.Jobs(j))
}
func (s *Server) jobFragment(w http.ResponseWriter, r *http.Request) {
	j, e := s.DB.Jobs()
	if e != nil {
		http.Error(w, "Falha ao atualizar a fila.", 500)
		return
	}
	render(w, r, pages.JobList(j))
}
func (s *Server) cancel(w http.ResponseWriter, r *http.Request) {
	if e := s.Worker.Cancel(chi.URLParam(r, "id")); e != nil {
		fail(w, r, "Não foi possível cancelar. O trabalho pode já ter terminado.")
		return
	}
	redirect(w, r, "/jobs")
}
func (s *Server) retry(w http.ResponseWriter, r *http.Request) {
	if e := s.Worker.Retry(chi.URLParam(r, "id")); e != nil {
		fail(w, r, e.Error())
		return
	}
	redirect(w, r, "/jobs")
}
func (s *Server) download(w http.ResponseWriter, r *http.Request) {
	j, e := s.DB.Job(chi.URLParam(r, "id"))
	if e != nil || j.Status != "completed" || j.Kind != "export" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Disposition", `attachment; filename="vodly-corte.mp4"`)
	http.ServeFile(w, r, filepath.Join(s.Dir, "exports", j.ID+".mp4"))
}
func Prepare(dir string) error {
	for _, name := range []string{"media", "uploads", "exports"} {
		if e := os.MkdirAll(filepath.Join(dir, name), 0700); e != nil {
			return e
		}
	}
	return nil
}
func Shutdown(ctx context.Context, s *http.Server) error {
	c, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return s.Shutdown(c)
}
