package domain

import (
	"math"
	"strings"
	"testing"
)

func TestValidateClip(t *testing.T) {
	for _, c := range []struct {
		name    string
		a, b, d float64
		valid   bool
	}{
		{"valid", 1, 3, 10, true}, {"whole", 0, 10, 10, true}, {"reversed", 3, 1, 10, false}, {"empty", 1, 1, 10, false}, {"negative", -1, 2, 10, false}, {"past end", 0, 11, 10, false}, {"invalid duration", 0, 2, math.NaN(), false}, {"nan", math.NaN(), 2, 10, false}, {"infinite", 0, math.Inf(1), 10, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			if valid := ValidateClip(c.a, c.b, c.d) == nil; valid != c.valid {
				t.Fatalf("valid=%v", valid)
			}
		})
	}
}
func TestSourceCanonicalizesWithoutTrackingOrCredentials(t *testing.T) {
	for _, raw := range []string{"https://youtu.be/abcdefghijk?utm_source=tracker", "https://www.youtube.com/shorts/abcdefghijk?token=private", "https://youtube.com/watch?v=abcdefghijk&api_key=private"} {
		got, platform, err := Source(raw)
		if err != nil || got != "https://www.youtube.com/watch?v=abcdefghijk" || platform != "YouTube" {
			t.Fatalf("canonicalization failed: %v", err)
		}
	}
	got, _, err := Source("https://www.twitch.tv/videos/123456?tracking=1")
	if err != nil || strings.Contains(got, "?") {
		t.Fatal("Twitch canonicalization failed")
	}
	for _, raw := range []string{"https://127.0.0.1/video", "https://youtube.com.evil.test/watch?v=abcdefghijk", "http://youtube.com/watch?v=abcdefghijk", "https://user:pass@youtube.com/watch?v=abcdefghijk", "https://youtube.com:443/watch?v=abcdefghijk", "https://youtube.com/@channel", "https://twitch.tv/somechannel", "https://twitch.tv/videos/not-an-id"} {
		if _, _, err := Source(raw); err == nil {
			t.Fatalf("unsupported source accepted: %s", raw)
		}
	}
}
