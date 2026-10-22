package server

import (
	"github.com/Aguiiiar/vodly/internal/database"
	"github.com/Aguiiiar/vodly/internal/domain"
	"github.com/Aguiiiar/vodly/internal/workers"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func testApp(t *testing.T) (*database.Store, http.Handler) {
	t.Helper()
	dir := t.TempDir()
	if err := Prepare(dir); err != nil {
		t.Fatal(err)
	}
	db, err := database.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	w := &workers.Worker{Store: db, Dir: dir}
	return db, (&Server{DB: db, Worker: w, Dir: dir}).Handler()
}
func request(h http.Handler, method, path, body string, headers map[string]string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, "http://127.0.0.1:8787"+path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for k, v := range headers {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}
func TestLocalHostAndCrossOriginProtection(t *testing.T) {
	db, h := testApp(t)
	w := request(h, "POST", "/import/url", "url=https://youtu.be/abcdefghijk", map[string]string{"Origin": "https://evil.test"})
	if w.Code != 403 {
		t.Fatalf("foreign origin status %d", w.Code)
	}
	jobs, _ := db.Jobs()
	if len(jobs) != 0 {
		t.Fatal("cross-origin request mutated data")
	}
	r := httptest.NewRequest("GET", "http://evil.test/", nil)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatalf("DNS rebinding host status %d", w.Code)
	}
	w = request(h, "GET", "/", "", nil)
	if w.Code != 200 || !strings.Contains(w.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'") {
		t.Fatal("local security headers missing")
	}
}
func TestLibraryEscapesTitlesAndReturnsHTMXFragments(t *testing.T) {
	db, h := testApp(t)
	db.AddVideo(domain.Video{ID: "safe-id", Title: "<script>alert(1)</script>", Source: "Arquivo local", Path: "media/safe/video.mp4", Duration: 4})
	w := request(h, "GET", "/", "", nil)
	html := w.Body.String()
	if strings.Contains(html, "<script>alert(1)") || !strings.Contains(html, "&lt;script&gt;") {
		t.Fatal("unescaped library title")
	}
	w = request(h, "GET", "/?q=not-found", "", map[string]string{"HX-Request": "true"})
	html = w.Body.String()
	if strings.Contains(html, "<!doctype") || strings.Contains(html, "<!DOCTYPE") || !strings.Contains(html, "Nenhum vídeo encontrado") {
		t.Fatal("incorrect fragment response")
	}
	w = request(h, "GET", "/", "", map[string]string{"HX-Request": "true", "HX-History-Restore-Request": "true"})
	if !strings.Contains(w.Body.String(), "<!doctype html>") {
		t.Fatal("history restore must return complete document")
	}
}
func TestInvalidClipDoesNotQueueWorkAndValidClipRedirects(t *testing.T) {
	db, h := testApp(t)
	db.AddVideo(domain.Video{ID: "v", Title: "Sample", Source: "Arquivo local", Path: "media/v/video.mp4", Duration: 4})
	for _, body := range []string{"start=NaN&end=3&format=original", "start=3&end=1&format=original", "start=0&end=5&format=original", "start=0&end=3&format=invalid"} {
		w := request(h, "POST", "/videos/v/export", body, nil)
		if w.Code != 400 {
			t.Fatalf("invalid interval status %d", w.Code)
		}
	}
	jobs, _ := db.Jobs()
	if len(jobs) != 0 {
		t.Fatal("invalid interval queued")
	}
	body := url.Values{"start": {"1"}, "end": {"3"}, "format": {"original"}}.Encode()
	w := request(h, "POST", "/videos/v/export", body, map[string]string{"HX-Request": "true"})
	if w.Header().Get("HX-Redirect") != "/jobs" {
		t.Fatal("missing HTMX redirect")
	}
	jobs, _ = db.Jobs()
	if len(jobs) != 1 || jobs[0].Start != 1 || jobs[0].End != 3 {
		t.Fatal("valid export not persisted")
	}
}

func TestDefaultClipEndDoesNotRoundPastVideoDuration(t *testing.T) {
	db, h := testApp(t)
	duration := 4.1236
	if err := db.AddVideo(domain.Video{ID: "fractional", Title: "Fractional duration", Source: "Arquivo local", Path: "media/fractional/video.mp4", Duration: duration}); err != nil {
		t.Fatal(err)
	}
	w := request(h, "GET", "/videos/fractional", "", nil)
	match := regexp.MustCompile(`id="end"[^>]*value="([^"]+)"`).FindStringSubmatch(w.Body.String())
	if len(match) != 2 {
		t.Fatal("default end field missing")
	}
	end, err := strconv.ParseFloat(match[1], 64)
	if err != nil || end > duration || duration-end >= 0.001 {
		t.Fatal("default interval falls outside media duration")
	}
	body := url.Values{"start": {"0"}, "end": {match[1]}, "format": {"original"}}.Encode()
	w = request(h, "POST", "/videos/fractional/export", body, map[string]string{"HX-Request": "true"})
	if w.Header().Get("HX-Redirect") != "/jobs" {
		t.Fatal("default full-video interval could not be exported")
	}
}

func TestJobFragmentShowsDownloadMetricsWithoutInventingPercentage(t *testing.T) {
	db, h := testApp(t)
	db.AddJob(domain.Job{ID: "download", Kind: "import", Title: "Video", URL: "https://www.twitch.tv/videos/123"})
	db.Claim()
	p := domain.JobProgress{Stage: "downloading", Downloaded: 1048576, Total: 2097152, Speed: 524288, ETA: 2, Progress: 50, ProgressKnown: true}
	db.Report("download", p)
	w := request(h, "GET", "/jobs/fragment", "", nil)
	html := w.Body.String()
	for _, want := range []string{"Baixando mídia", "1.0 MB de 2.0 MB", "512.0 KB/s", "50% desta etapa"} {
		if !strings.Contains(html, want) {
			t.Fatalf("missing visible metric: %s", want)
		}
	}
	p.Total = 0
	p.ProgressKnown = false
	p.ETA = -1
	db.Report("download", p)
	w = request(h, "GET", "/jobs/fragment", "", nil)
	html = w.Body.String()
	if strings.Contains(html, "50% desta etapa") || !strings.Contains(html, "progresso ainda não informado") {
		t.Fatal("unknown progress presented as a numeric percentage")
	}
}
