package domain

import (
	"fmt"
	"math"
	"net/url"
	"regexp"
	"strings"
)

type Video struct {
	ID, Title, Source, Path, Created string
	Duration                         float64
}
type Job struct {
	ID, VideoID, Kind, Title, Status, Error, URL, Format, Created string
	Start, End                                                    float64
	Progress                                                      int
	Stage, Started, Updated, PrepareMode                          string
	ProgressKnown, TotalEstimated                                 bool
	Downloaded, Total, ETA                                        int64
	Speed                                                         float64
	Fragment, Fragments                                           int
}
type Tool struct {
	Name, Purpose string
	Available     bool
}

func Seconds(v float64) string { return fmt.Sprintf("%.3f", v) }

// ClipEnd never rounds the editable limit past the actual media duration.
func ClipEnd(v float64) string { return fmt.Sprintf("%.3f", math.Floor(v*1000)/1000) }
func Time(v float64) string    { s := int(v); return fmt.Sprintf("%02d:%02d:%02d", s/3600, s/60%60, s%60) }
func ValidateClip(start, end, duration float64) error {
	if duration <= 0 || math.IsNaN(duration) || math.IsInf(duration, 0) || math.IsNaN(start) || math.IsNaN(end) || math.IsInf(start, 0) || math.IsInf(end, 0) || start < 0 || end <= start || end > duration {
		return fmt.Errorf("O corte deve começar antes do fim e estar dentro da duração do vídeo.")
	}
	return nil
}

var youtubeID = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)
var twitchID = regexp.MustCompile(`^[0-9]{1,20}$`)

// Canonicalize supported public video URLs; discard tracking and sensitive query strings.
func Source(raw string) (string, string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" {
		return "", "", fmt.Errorf("Use um link HTTPS público do YouTube ou da Twitch, sem porta ou credenciais.")
	}
	host := strings.ToLower(u.Hostname())
	switch host {
	case "youtu.be", "youtube.com", "www.youtube.com", "m.youtube.com":
		id := ""
		parts := strings.Split(strings.Trim(u.Path, "/"), "/")
		if host == "youtu.be" && len(parts) == 1 {
			id = parts[0]
		}
		if host != "youtu.be" && u.Path == "/watch" {
			id = u.Query().Get("v")
		}
		if host != "youtu.be" && len(parts) == 2 && (parts[0] == "shorts" || parts[0] == "live") {
			id = parts[1]
		}
		if youtubeID.MatchString(id) {
			return "https://www.youtube.com/watch?v=" + id, "YouTube", nil
		}
	case "twitch.tv", "www.twitch.tv":
		parts := strings.Split(strings.Trim(u.Path, "/"), "/")
		if len(parts) == 2 && parts[0] == "videos" && twitchID.MatchString(parts[1]) {
			return "https://www.twitch.tv/videos/" + parts[1], "Twitch", nil
		}
	}
	return "", "", fmt.Errorf("Cole o link de um vídeo do YouTube ou de um VOD em twitch.tv/videos/ID. Captura de lives virá em outra etapa.")
}
func Label(status string) string {
	switch status {
	case "queued":
		return "Na fila"
	case "running":
		return "Processando"
	case "completed":
		return "Concluído"
	case "failed":
		return "Falhou"
	case "cancelled":
		return "Cancelado"
	}
	return status
}

// JobProgress contains only normalized metrics; raw subprocess output is never persisted.
type JobProgress struct {
	Stage, Title, PrepareMode     string
	Progress                      int
	ProgressKnown, TotalEstimated bool
	Downloaded, Total, ETA        int64
	Speed                         float64
	Fragment, Fragments           int
}
