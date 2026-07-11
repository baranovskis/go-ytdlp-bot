package dashboard

import (
	"context"
	"net/http"
	"time"

	"github.com/baranovskis/go-ytdlp-bot/internal/ytdlp"
)

// renderHome renders the dashboard home page. updateResult/updateOK carry the
// outcome of a yt-dlp update, when one was just triggered.
func (s *Server) renderHome(w http.ResponseWriter, r *http.Request, updateResult string, updateOK bool) {
	stats, _ := s.DB.GetStats()

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	version, err := ytdlp.InstalledVersion(ctx)
	if err != nil {
		s.Logger.Warn().Str("reason", err.Error()).Msg("failed to read yt-dlp version")
	}

	tmplMap["home.html"].ExecuteTemplate(w, "layout", map[string]any{
		"Stats":        stats,
		"YtDlpVersion": version,
		"UpdateResult": updateResult,
		"UpdateOK":     updateOK,
	})
}

// updateYtDlpHandler upgrades the yt-dlp binary to the latest stable release.
func (s *Server) updateYtDlpHandler(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
	defer cancel()

	out, err := ytdlp.Update(ctx)
	if err != nil {
		s.Logger.Error().Str("reason", err.Error()).Str("output", out).Msg("failed to update yt-dlp")
		msg := out
		if msg == "" {
			msg = err.Error()
		}
		s.renderHome(w, r, msg, false)
		return
	}

	if out == "" {
		out = "yt-dlp is already up to date."
	}
	s.Logger.Info().Str("output", out).Msg("yt-dlp updated")
	s.renderHome(w, r, out, true)
}
