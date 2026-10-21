package services

import (
	"context"
	"testing"
	"time"
)

func TestCancelKillsProcessGroup(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	start := time.Now()
	err := Command(ctx, "sh", "-c", "sleep 30 & wait").Run()
	if err == nil || time.Since(start) > 2*time.Second {
		t.Fatal("external process group did not stop promptly")
	}
}
