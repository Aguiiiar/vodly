package database

import (
	"database/sql"
	"github.com/Aguiiiar/vodly/internal/domain"
	"github.com/Aguiiiar/vodly/migrations"
	"path/filepath"
	"testing"
)

func TestJobAndVideoCompletionAreAtomic(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err = s.AddJob(domain.Job{ID: "import", Kind: "import", Title: "Original"}); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Claim(); err != nil {
		t.Fatal(err)
	}
	v := domain.Video{ID: "import", Title: "Original", Source: "Arquivo local", Path: "media/import/video.mp4", Duration: 4}
	if err = s.Complete("import", &v); err != nil {
		t.Fatal(err)
	}
	j, _ := s.Job("import")
	if j.Status != "completed" || j.Progress != 100 {
		t.Fatal("completed job not durable")
	}
	if _, err = s.Video("import"); err != nil {
		t.Fatal("library entry not durable")
	}
	if err = s.Transition("import", "completed", "queued", ""); err == nil {
		t.Fatal("completed job was requeued")
	}
	// A duplicate library insert must also roll back the job update.
	s.AddJob(domain.Job{ID: "duplicate", Kind: "import", Title: "Duplicate"})
	s.Claim()
	if err = s.Complete("duplicate", &v); err == nil {
		t.Fatal("expected duplicate insert failure")
	}
	j, _ = s.Job("duplicate")
	if j.Status != "running" {
		t.Fatal("failed transaction partially committed")
	}
	s.Transition("duplicate", "running", "cancelled", "")
	if err = s.Complete("duplicate", nil); err == nil {
		t.Fatal("cancelled job completed")
	}
}
func TestRecoveryPreservesQueueAndRequiresRetryForInterruptedJobs(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	s.AddJob(domain.Job{ID: "a", Kind: "import", Title: "Active"})
	s.Claim()
	s.AddJob(domain.Job{ID: "b", Kind: "import", Title: "Waiting"})
	s.Close()
	s, err = Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err = s.Recover(); err != nil {
		t.Fatal(err)
	}
	a, _ := s.Job("a")
	b, _ := s.Job("b")
	if a.Status != "failed" || a.Error == "" || b.Status != "queued" {
		t.Fatal("restart states incorrect")
	}
	if err = s.Transition("a", "failed", "queued", ""); err != nil {
		t.Fatal(err)
	}
}

func TestProgressMigrationPreservesLegacyJobsAndIsIdempotent(t *testing.T) {
	dir := t.TempDir()
	legacy, err := sql.Open("sqlite", filepath.Join(dir, "vodly.db"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = legacy.Exec(migrations.Initial); err != nil {
		t.Fatal(err)
	}
	if _, err = legacy.Exec("INSERT INTO jobs(id,kind,title,status) VALUES('old','import','Legacy video','failed')"); err != nil {
		t.Fatal(err)
	}
	legacy.Close()
	for range 2 {
		s, err := Open(dir)
		if err != nil {
			t.Fatal(err)
		}
		old, err := s.Job("old")
		if err != nil || old.Title != "Legacy video" || old.Status != "failed" {
			t.Fatal("legacy job was not preserved")
		}
		s.Close()
	}
}

func TestDownloadMetricsSurviveRestartAndIgnoreCancelledJobs(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	s.AddJob(domain.Job{ID: "remote", Kind: "import", Title: "Initial"})
	s.Claim()
	p := domain.JobProgress{Stage: "downloading", Title: "Real title", Progress: 42, ProgressKnown: true, Downloaded: 420, Total: 1000, Speed: 100, ETA: 6}
	if err = s.Report("remote", p); err != nil {
		t.Fatal(err)
	}
	s.Close()
	s, err = Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	j, err := s.Job("remote")
	if err != nil || j.Title != "Real title" || j.Downloaded != 420 || j.Progress != 42 || j.ETA != 6 || !j.ProgressKnown || j.Started == "" {
		t.Fatalf("metrics not durable: %+v %v", j, err)
	}
	s.Transition("remote", "running", "cancelled", "")
	p.Downloaded = 900
	s.Report("remote", p)
	j, _ = s.Job("remote")
	if j.Downloaded != 420 {
		t.Fatal("late event overwrote cancelled metrics")
	}
}
