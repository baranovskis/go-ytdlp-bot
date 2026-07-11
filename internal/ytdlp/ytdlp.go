package ytdlp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/baranovskis/go-ytdlp-bot/internal/config"
	"github.com/lrstanley/go-ytdlp"
	"github.com/rs/zerolog"
)

type YtDlp struct {
	Command *ytdlp.Command
}

func buildFFmpegArgs(encoder string, threads int) string {
	switch encoder {
	case "h264_nvenc":
		return "ffmpeg:-c:v h264_nvenc -preset p4 -cq 23 -pix_fmt yuv420p -c:a aac -movflags +faststart"
	case "h264_vaapi":
		return "ffmpeg:-vaapi_device /dev/dri/renderD128 -vf format=nv12,hwupload -c:v h264_vaapi -global_quality 23 -c:a aac -movflags +faststart"
	case "h264_qsv":
		return "ffmpeg:-c:v h264_qsv -preset fast -global_quality 23 -c:a aac -movflags +faststart"
	default:
		return fmt.Sprintf("ffmpeg:-threads %d -c:v libx264 -preset fast -crf 23 -pix_fmt yuv420p -c:a aac -movflags +faststart", threads)
	}
}

func Init(cfg *config.Config, log zerolog.Logger) *YtDlp {
	maxHeight := cfg.Video.GetMaxHeight()
	threads := cfg.Video.GetThreads()
	encoder := cfg.Video.GetEncoder()

	log.Info().
		Str("encoder", encoder).
		Int("max_height", maxHeight).
		Int("threads", threads).
		Msg("video settings initialized")

	command := ytdlp.New().
		Verbose().
		FormatSort(fmt.Sprintf("res:%d,vcodec:h264", maxHeight)).
		Format(fmt.Sprintf(
			"bestvideo[vcodec^=avc1][height<=%d]+bestaudio[ext=m4a]/bestvideo[ext=mp4][height<=%d]+bestaudio[ext=m4a]/best[height<=%d]/mp4",
			maxHeight, maxHeight, maxHeight,
		)).
		MergeOutputFormat("mp4").
		RecodeVideo("mp4").
		PostProcessorArgs(buildFFmpegArgs(encoder, threads)).
		NoOverwrites().
		NoPlaylist().
		PlaylistItems("1:1").
		ConcurrentFragments(5).
		Continue().
		NoProgress().
		ProgressFunc(100*time.Millisecond, func(prog ytdlp.ProgressUpdate) {
			log.Debug().
				Str("file", prog.Filename).
				Str("format", prog.Info.Format).
				Str("percent", prog.PercentString()).
				Dur("eta", prog.ETA()).
				Msgf("yt-dlp - %s", prog.Status)
		}).
		SetWorkDir(cfg.Storage.Path).
		Output("%(extractor)s_%(id)s.%(ext)s").
		PrintJSON()

	return &YtDlp{
		Command: command,
	}
}

func (b *YtDlp) Cookies(file string) {
	b.Command.Cookies(file)
}

// InstalledVersion returns the version of the yt-dlp binary currently in use
// (e.g. "2026.03.17"). It shells out to `yt-dlp --version` using the binary
// that go-ytdlp resolved at startup.
func InstalledVersion(ctx context.Context) (string, error) {
	r, err := ytdlp.New().Version(ctx)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(r.Stdout), nil
}

// Update upgrades the yt-dlp binary in place to the latest stable release and
// returns yt-dlp's own output describing what happened. The upgraded binary is
// picked up immediately by subsequent downloads in this process.
func Update(ctx context.Context) (string, error) {
	r, err := ytdlp.New().UpdateTo(ctx, "stable@latest")
	if r != nil {
		out := strings.TrimSpace(r.Stdout + "\n" + r.Stderr)
		return out, err
	}
	return "", err
}

func (b *YtDlp) Run(ctx context.Context, url ...string) (*Info, error) {
	r, err := b.Command.Run(ctx, url...)
	if err != nil {
		return nil, err
	}

	var info Info
	if err = json.Unmarshal([]byte(r.Stdout), &info); err != nil {
		return nil, err
	}

	return &info, nil
}
