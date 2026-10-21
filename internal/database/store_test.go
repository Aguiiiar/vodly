package database

import (
	"github.com/Aguiiiar/vodly/internal/domain"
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
