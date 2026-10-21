package services

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/Aguiiiar/vodly/internal/domain"
	"io"
	"math"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// Commands run without a shell; a cancelled job kills the entire process group.
func Command(ctx context.Context, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
	cmd.WaitDelay = 3 * time.Second
	return cmd
}
func Tools() []domain.Tool {
	out := []domain.Tool{{Name: "ffmpeg", Purpose: "Preview e exportação de cortes"}, {Name: "ffprobe", Purpose: "Leitura de duração e metadados"}, {Name: "yt-dlp", Purpose: "Importação de vídeos por URL"}, {Name: "streamlink", Purpose: "Captura de lives · próxima etapa"}}
	for i := range out {
		_, e := exec.LookPath(out[i].Name)
		out[i].Available = e == nil
	}
	return out
}
func Probe(ctx context.Context, path string) (float64, error) {
	b, err := Command(ctx, "ffprobe", "-v", "error", "-protocol_whitelist", "file,pipe", "-show_entries", "format=duration:stream=codec_type", "-of", "json", path).Output()
	if err != nil {
		return 0, fmt.Errorf("Não foi possível ler o vídeo. Confira o arquivo e a instalação do FFprobe.")
	}
	var p struct {
		Format  struct{ Duration string }
		Streams []struct {
			CodecType string `json:"codec_type"`
		}
	}
	if json.Unmarshal(b, &p) != nil {
		return 0, fmt.Errorf("Metadados de vídeo inválidos.")
	}
	d, e := strconv.ParseFloat(p.Format.Duration, 64)
	hasVideo := false
	for _, s := range p.Streams {
		hasVideo = hasVideo || s.CodecType == "video"
	}
	if e != nil || d <= 0 || math.IsNaN(d) || math.IsInf(d, 0) || !hasVideo {
		return 0, fmt.Errorf("O arquivo precisa conter um vídeo com duração válida.")
	}
	return d, nil
}
func Thumbnail(ctx context.Context, path, out string) error {
	return Command(ctx, "ffmpeg", "-nostdin", "-v", "error", "-y", "-protocol_whitelist", "file,pipe", "-i", path, "-frames:v", "1", "-vf", "scale=640:-2", out).Run()
}
func Export(ctx context.Context, path, out, format string, start, end float64, progress func(int)) error {
	args := []string{"-nostdin", "-v", "error", "-y", "-ss", domain.Seconds(start), "-protocol_whitelist", "file,pipe", "-i", path, "-t", domain.Seconds(end - start), "-map", "0:v:0", "-map", "0:a?"}
	filter := "scale=trunc(iw/2)*2:trunc(ih/2)*2"
	switch format {
	case "vertical":
		filter = "scale=1080:1920:force_original_aspect_ratio=increase,crop=1080:1920"
	case "square":
		filter = "scale=1080:1080:force_original_aspect_ratio=increase,crop=1080:1080"
	}
	args = append(args, "-vf", filter, "-c:v", "libx264", "-preset", "fast", "-crf", "22", "-pix_fmt", "yuv420p", "-c:a", "aac", "-movflags", "+faststart", "-progress", "pipe:1", out)
	cmd := Command(ctx, "ffmpeg", args...)
	pipe, e := cmd.StdoutPipe()
	if e != nil {
		return e
	}
	cmd.Stderr = io.Discard
	if e = cmd.Start(); e != nil {
		return fmt.Errorf("FFmpeg não disponível para exportação.")
	}
	buf := make([]byte, 4096)
	pending := ""
	for {
		n, e := pipe.Read(buf)
		pending += string(buf[:n])
		lines := strings.Split(pending, "\n")
		pending = lines[len(lines)-1]
		for _, line := range lines[:len(lines)-1] {
			if strings.HasPrefix(line, "out_time_us=") {
				us, _ := strconv.ParseFloat(strings.TrimPrefix(line, "out_time_us="), 64)
				progress(min(99, int(us/1e6/(end-start)*100)))
			}
		}
		if e != nil {
			break
		}
	}
	if e = cmd.Wait(); e != nil {
		return fmt.Errorf("Não foi possível exportar o corte. Confira o arquivo de origem e tente novamente.")
	}
	return nil
}
