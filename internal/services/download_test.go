package services

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Aguiiiar/vodly/internal/domain"
)

func TestDownloadEventsKnownEstimatedAndUnknownTotals(t *testing.T) {
	cases := []struct {
		name, line string
		known      bool
		percent    int
		estimated  bool
		eta        int64
	}{
		{"known", `vodly-progress:{"downloaded":512,"total":1024,"speed":256,"eta":2}`, true, 50, false, 2},
		{"fragments", `vodly-progress:{"downloaded":512,"estimated":2048,"fragment":2,"fragments":4}`, true, 50, true, -1},
		{"unknown", `vodly-progress:{"downloaded":512,"total":"NA","estimated":null,"eta":"NA"}`, false, 0, false, -1},
		{"finished", `vodly-progress:{"status":"finished","downloaded":512}`, true, 100, false, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p, ok := ParseDownloadEvent(c.line)
			if !ok || p.Stage != "downloading" || p.ProgressKnown != c.known || p.Progress != c.percent || p.TotalEstimated != c.estimated || p.ETA != c.eta {
				t.Fatalf("unexpected normalized metrics: %+v", p)
			}
		})
	}
	for _, line := range []string{`ERROR: a signed URL or private diagnostic`, `vodly-progress:not-json`} {
		if _, ok := ParseDownloadEvent(line); ok {
			t.Fatal("arbitrary diagnostic treated as progress")
		}
	}
}

func TestDownloadErrorDoesNotExposeRawDiagnostics(t *testing.T) {
	dir := t.TempDir()
	executable := filepath.Join(dir, "yt-dlp")
	body := "#!/bin/sh\necho 'ERROR: HTTP Error 403: Forbidden https://cdn.example.test/path?authorization=private-diagnostic' >&2\nexit 1\n"
	if err := os.WriteFile(executable, []byte(body), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	err := Download(context.Background(), "https://www.twitch.tv/videos/123", dir, func(domain.JobProgress) {})
	if err == nil || !strings.Contains(err.Error(), "403") || strings.Contains(err.Error(), "cdn.example") || strings.Contains(err.Error(), "private-diagnostic") {
		t.Fatalf("unsafe diagnostic: %v", err)
	}
}

// Real yt-dlp downloads a synthetic HLS stream from loopback. This protects the
// CLI protocol (--print must not turn the actual download into a simulation).
func TestRealYTDLPDownloadsHLSAndReportsMetrics(t *testing.T) {
	for _, tool := range []string{"yt-dlp", "ffmpeg", "ffprobe"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip("requires " + tool)
		}
	}
	dir := t.TempDir()
	source := filepath.Join(dir, "source")
	out := filepath.Join(dir, "output")
	os.Mkdir(source, 0700)
	os.Mkdir(out, 0700)
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	args := []string{"-v", "error", "-f", "lavfi", "-i", "testsrc2=size=320x180:rate=10", "-f", "lavfi", "-i", "sine=frequency=440", "-t", "3", "-c:v", "libx264", "-pix_fmt", "yuv420p", "-g", "10", "-c:a", "aac", "-f", "hls", "-hls_time", "1", "-hls_list_size", "0", "-hls_segment_filename", filepath.Join(source, "segment-%03d.ts"), filepath.Join(source, "index.m3u8")}
	if b, err := Command(ctx, "ffmpeg", args...).CombinedOutput(); err != nil {
		t.Fatalf("fixture: %v %s", err, b)
	}
	master := "#EXTM3U\n#EXT-X-STREAM-INF:BANDWIDTH=1000000,RESOLUTION=320x180,CODECS=\"avc1.64001e,mp4a.40.2\"\nindex.m3u8\n"
	os.WriteFile(filepath.Join(source, "master.m3u8"), []byte(master), 0600)
	server := httptest.NewServer(http.FileServer(http.Dir(source)))
	defer server.Close()
	var events []domain.JobProgress
	if err := Download(ctx, server.URL+"/master.m3u8", out, func(p domain.JobProgress) { events = append(events, p) }); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(out, "source.mp4")
	st, err := os.Stat(path)
	if err != nil || st.Size() == 0 {
		t.Fatal("download did not produce media")
	}
	hasBytes, hasTitle := false, false
	for _, p := range events {
		hasBytes = hasBytes || p.Downloaded > 0
		hasTitle = hasTitle || p.Title != ""
	}
	if !hasBytes || !hasTitle {
		t.Fatalf("missing real metrics or metadata: %d events", len(events))
	}
	info, err := Inspect(ctx, path)
	if err != nil || !info.BrowserCompatible {
		t.Fatalf("downloaded media incompatible: %+v %v", info, err)
	}
	prepared := filepath.Join(out, "prepared.mp4")
	if err = Prepare(ctx, path, prepared, info, func(int) {}); err != nil {
		t.Fatal(err)
	}
	duration, err := Probe(ctx, prepared)
	if err != nil || duration < 2.9 || duration > 3.3 {
		t.Fatalf("prepared duration: %f %v", duration, err)
	}
}

func TestHLSByteLimitStopsTransferWithoutDeletingPartialFile(t *testing.T) {
	dir := t.TempDir()
	partial := filepath.Join(dir, "source.mp4.part")
	if err := os.WriteFile(partial, []byte("retained partial fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	executable := filepath.Join(dir, "yt-dlp")
	body := "#!/bin/sh\necho 'vodly-progress:{\"downloaded\":34359738369,\"total\":null}'\nsleep 30\n"
	if err := os.WriteFile(executable, []byte(body), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	err := Download(ctx, "https://www.twitch.tv/videos/123", dir, func(domain.JobProgress) {})
	if err == nil || !strings.Contains(err.Error(), "32 GB") {
		t.Fatalf("size cap not enforced: %v", err)
	}
	if _, err = os.Stat(partial); err != nil {
		t.Fatal("partial file deleted after limit")
	}
}
