package workers

import (
	"context"
	"encoding/json"
	"github.com/Aguiiiar/vodly/internal/database"
	"github.com/Aguiiiar/vodly/internal/domain"
	"github.com/Aguiiiar/vodly/internal/services"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestRealMediaImportPreviewAndExport(t *testing.T) {
	for _, tool := range []string{"ffmpeg", "ffprobe"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip("requires " + tool)
		}
	}
	dir := t.TempDir()
	for _, p := range []string{"uploads", "media", "exports"} {
		if err := os.Mkdir(filepath.Join(dir, p), 0700); err != nil {
			t.Fatal(err)
		}
	}
	db, err := database.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	sample := filepath.Join(dir, "uploads", "sample.mp4")
	if out, err := services.Command(ctx, "ffmpeg", "-v", "error", "-f", "lavfi", "-i", "testsrc2=size=720x480:rate=10,setsar=32/27", "-f", "lavfi", "-i", "sine=frequency=440", "-t", "4", "-c:v", "libx264", "-pix_fmt", "yuv420p", "-c:a", "aac", sample).CombinedOutput(); err != nil {
		t.Fatalf("fixture: %v %s", err, out)
	}
	worker := &Worker{Store: db, Dir: dir}
	done := make(chan struct{})
	go func() { defer close(done); worker.Run(ctx) }()
	defer func() { cancel(); <-done }()
	if err = db.AddJob(domain.Job{ID: "sample", Kind: "import", Title: "Synthetic sample", Format: "original"}); err != nil {
		t.Fatal(err)
	}
	wait := func(id string) {
		t.Helper()
		for {
			j, e := db.Job(id)
			if e != nil {
				t.Fatal(e)
			}
			if j.Status == "completed" {
				return
			}
			if j.Status == "failed" {
				t.Fatalf("%s failed: %s", id, j.Error)
			}
			select {
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			case <-time.After(100 * time.Millisecond):
			}
		}
	}
	wait("sample")
	v, err := db.Video("sample")
	if err != nil || v.Duration < 3.9 || v.Duration > 4.1 {
		t.Fatalf("import metadata: %v %+v", err, v)
	}
	if _, err = os.Stat(filepath.Join(dir, "media", "sample", "cover.jpg")); err != nil {
		t.Fatal("cover not generated")
	}
	if _, err = os.Stat(sample); !os.IsNotExist(err) {
		t.Fatal("original upload retained after success")
	}
	for _, format := range []string{"original", "vertical", "square"} {
		id := "cut-" + format
		if err = db.AddJob(domain.Job{ID: id, VideoID: "sample", Kind: "export", Title: "Test clip", Format: format, Start: 1, End: 3}); err != nil {
			t.Fatal(err)
		}
		wait(id)
		path := filepath.Join(dir, "exports", id+".mp4")
		d, err := services.Probe(ctx, path)
		if err != nil || d < 1.9 || d > 2.2 {
			t.Fatalf("clip duration %v %v", d, err)
		}
		b, err := services.Command(ctx, "ffprobe", "-v", "error", "-show_entries", "stream=codec_type,width,height,sample_aspect_ratio,display_aspect_ratio", "-of", "json", path).Output()
		if err != nil {
			t.Fatal(err)
		}
		var info struct {
			Streams []struct {
				CodecType     string `json:"codec_type"`
				Width, Height int
				SAR           string `json:"sample_aspect_ratio"`
				DAR           string `json:"display_aspect_ratio"`
			}
		}
		if err = json.Unmarshal(b, &info); err != nil {
			t.Fatal(err)
		}
		hasAudio, hasVideo := false, false
		for _, s := range info.Streams {
			if s.CodecType == "audio" {
				hasAudio = true
			}
			if s.CodecType == "video" {
				hasVideo = true
				// The anamorphic source displays at 16:9 despite its 720×480 frame.
				wantDAR := map[string]string{"original": "16:9", "vertical": "9:16", "square": "1:1"}[format]
				if s.DAR != wantDAR || (format != "original" && s.SAR != "1:1") {
					t.Fatalf("%s: display ratio %s (want %s), pixel ratio %s", format, s.DAR, wantDAR, s.SAR)
				}
				if format == "vertical" && (s.Width != 1080 || s.Height != 1920) {
					t.Fatal("incorrect vertical format")
				}
				if format == "square" && (s.Width != 1080 || s.Height != 1080) {
					t.Fatal("incorrect square format")
				}
			}
		}
		if !hasAudio || !hasVideo {
			t.Fatal("export missing audio or video")
		}
	}
}
func TestCancelQueuedAndRetryRespectsActiveCleanup(t *testing.T) {
	db, err := database.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	w := &Worker{Store: db}
	db.AddJob(domain.Job{ID: "pending", Kind: "import", Title: "Pending"})
	if err = w.Cancel("pending"); err != nil {
		t.Fatal(err)
	}
	j, _ := db.Job("pending")
	if j.Status != "cancelled" {
		t.Fatal("cancel not durable")
	}
	w.active = "pending"
	if err = w.Retry("pending"); err == nil {
		t.Fatal("retry raced process cleanup")
	}
	w.active = ""
	if err = w.Retry("pending"); err != nil {
		t.Fatal(err)
	}
	j, _ = db.Job("pending")
	if j.Status != "queued" {
		t.Fatal("retry not durable")
	}
}
