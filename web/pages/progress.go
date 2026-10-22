package pages

import (
	"fmt"
	"github.com/Aguiiiar/vodly/internal/domain"
	"strings"
	"time"
)

func bytesLabel(n int64) string {
	if n <= 0 {
		return "0 B"
	}
	units := []string{"B", "KB", "MB", "GB", "TB"}
	v := float64(n)
	i := 0
	for v >= 1024 && i < len(units)-1 {
		v /= 1024
		i++
	}
	if i == 0 {
		return fmt.Sprintf("%d B", n)
	}
	return fmt.Sprintf("%.1f %s", v, units[i])
}
func transferred(j domain.Job) string {
	s := bytesLabel(j.Downloaded)
	if j.Total > 0 {
		approx := ""
		if j.TotalEstimated {
			approx = "≈ "
		}
		s += " de " + approx + bytesLabel(j.Total)
	}
	return s
}
func speedLabel(speed float64) string {
	if speed <= 0 {
		return "Calculando…"
	}
	return bytesLabel(int64(speed)) + "/s"
}
func etaLabel(seconds int64) string {
	if seconds < 0 {
		return "Calculando…"
	}
	if seconds == 0 {
		return "Finalizando…"
	}
	return durationLabel(seconds)
}
func durationLabel(seconds int64) string {
	if seconds < 60 {
		return fmt.Sprintf("%d s", seconds)
	}
	if seconds < 3600 {
		return fmt.Sprintf("%d min %02d s", seconds/60, seconds%60)
	}
	return fmt.Sprintf("%d h %02d min", seconds/3600, seconds/60%60)
}
func elapsedLabel(j domain.Job) string {
	start, err := time.Parse("2006-01-02 15:04:05", j.Started)
	if err != nil {
		return "Aguardando início"
	}
	end := time.Now().UTC()
	if j.Status != "running" {
		if at, err := time.Parse("2006-01-02 15:04:05", j.Updated); err == nil {
			end = at
		}
	}
	return durationLabel(max(0, int64(end.Sub(start).Seconds())))
}
func phase(j domain.Job) int {
	if j.Status == "completed" {
		return 4
	}
	if j.Status == "queued" {
		return 0
	}
	switch j.Stage {
	case "consulting":
		return 1
	case "downloading", "merging":
		return 2
	case "verifying", "preparing", "thumbnail", "exporting":
		return 3
	}
	return 0
}
func stageLabel(j domain.Job) string {
	if j.Status == "queued" {
		return "Aguardando sua vez na fila"
	}
	if j.Status == "cancelled" {
		return "Processamento cancelado"
	}
	if j.Status == "failed" {
		return "O processamento foi interrompido"
	}
	if j.Status == "completed" {
		if j.Kind == "export" {
			return "Seu MP4 está pronto para baixar"
		}
		return "Vídeo pronto para editar"
	}
	switch j.Stage {
	case "consulting":
		return "Consultando o vídeo na plataforma"
	case "downloading":
		return "Baixando mídia"
	case "merging":
		return "Reunindo áudio e vídeo"
	case "verifying":
		return "Verificando o arquivo baixado"
	case "preparing":
		if j.PrepareMode == "remuxing" {
			return "Organizando o MP4, sem reconverter o vídeo"
		}
		return "Convertendo para reprodução no navegador"
	case "thumbnail":
		return "Criando a capa da biblioteca"
	case "exporting":
		return "Gerando o corte em MP4"
	}
	return "Iniciando processamento"
}
func percentLabel(j domain.Job) string {
	if !j.ProgressKnown {
		return "Aguardando informações da ferramenta"
	}
	prefix := ""
	if j.Stage == "downloading" && j.TotalEstimated {
		prefix = "≈ "
	}
	return fmt.Sprintf("%s%d%% desta etapa", prefix, j.Progress)
}
func updateLabel(j domain.Job) string {
	at, err := time.Parse("2006-01-02 15:04:05", j.Updated)
	if err != nil {
		return "Aguardando o início do processamento"
	}
	n := max(0, int64(time.Since(at).Seconds()))
	if n < 5 {
		return "Informações atualizadas agora"
	}
	return "Última informação há " + durationLabel(n)
}
func jobType(j domain.Job) string {
	if j.Kind == "export" {
		return "Exportação · MP4 · " + domain.Time(j.End-j.Start)
	}
	if j.URL == "" {
		return "Importação · Arquivo local"
	}
	if strings.Contains(j.URL, "twitch.tv/") {
		return "Importação · Twitch"
	}
	return "Importação · YouTube"
}
