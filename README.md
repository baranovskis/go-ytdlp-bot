# go-ytdlp-bot

A small Telegram bot that grabs videos from links people drop in a chat. Paste a
TikTok / Instagram / YouTube / X link into a group and the bot downloads it with
[yt-dlp](https://github.com/yt-dlp/yt-dlp), re-encodes it to something every phone
can play, and posts the video straight back into the chat.

I built it because sharing short videos in group chats is annoying — half the
apps won't preview the link, and nobody wants to leave the chat to watch a
10-second clip. This just does it for you.

It also ships with a little web dashboard so you can see what's being downloaded,
tail the logs, manage who's allowed to use the bot, and tweak the URL rules
without touching the config file.

## What it does

- Watches group and private chats for links and downloads them automatically.
- Re-encodes everything to H.264 / AAC MP4 so it plays on iOS, Android and desktop.
- Caches recent downloads so the same link isn't fetched twice in a row.
- Access control that's on by default — new groups and users show up as "pending"
  and you approve them from the dashboard.
- Per-site URL rules (which hosts to handle, optional path regex, query-string
  stripping, and a cookies file for logged-in downloads).
- Optional GPU encoding (Intel/AMD VAAPI, NVIDIA NVENC, Intel QSV) with CPU
  fallback.
- SQLite for storage, so there's no separate database to run.
- Update yt-dlp straight from the dashboard when a site changes something and
  breaks extraction (see [Keeping yt-dlp up to date](#keeping-yt-dlp-up-to-date)).

## Getting started

You'll need a Telegram bot token first:

1. Talk to [@BotFather](https://t.me/BotFather), create a bot, and copy the token.
2. Still in BotFather, send `/setprivacy`, pick your bot, and choose **Disable**.
   Without this the bot can't see normal messages in groups.

### Running with Docker (the easy way)

```bash
cp config.yaml.example config.yaml
# edit config.yaml and paste in your bot token + a dashboard password
docker compose up -d
```

Then open <http://localhost:8080>, log in with the dashboard credentials from your
config, add the bot to a group, and approve the group when it appears on the
**Access** page. That's it — drop a link in the group and it should reply with the
video.

The `docker-compose.yml` mounts `./config.yaml` and a `./data` directory. The
`data` directory holds the SQLite database and the yt-dlp binary, so keep it
around between restarts.

### Running from source

```bash
go build -o go-ytdlp-bot ./cmd/go-ytdlp-bot
./go-ytdlp-bot -c config.yaml
```

You'll need `ffmpeg` on the machine. yt-dlp is downloaded automatically on first
run, so you don't have to install it yourself.

## Configuration

Everything lives in `config.yaml` — copy `config.yaml.example` and fill it in.

```yaml
bot:
  token: "<your telegram bot token>"
storage:
  path: "temp"
  removeAfterReply: true      # delete the file after sending it
cache:
  ttl: "5m"                   # don't re-download the same link within this window
database:
  path: "data/bot.db"
dashboard:
  port: 8080
  username: "admin"
  password: "changeme"        # please actually change this
video:
  maxHeight: 720              # cap resolution to keep files small
  threads: 2
  encoder: "auto"             # auto, libx264, h264_nvenc, h264_vaapi, h264_qsv
```

### Video encoding

Leave `encoder: "auto"` and the bot picks hardware encoding if it finds an Intel/AMD
GPU (`/dev/dri/renderD128`), otherwise it falls back to CPU (`libx264`). If you want
to force something specific:

| Encoder      | Hardware            |
|--------------|---------------------|
| `libx264`    | CPU (works anywhere)|
| `h264_vaapi` | Intel / AMD GPU     |
| `h264_nvenc` | NVIDIA GPU          |
| `h264_qsv`   | Intel Quick Sync    |

For GPU encoding in Docker use the `main-vaapi` image and pass the device through —
there's a commented-out block in `docker-compose.yml` showing how.

### URL rules and cookies

The bot decides what to download based on the rules under **Filters** in the
dashboard. A sensible default set (TikTok, YouTube, Instagram, X/Twitter, Reddit,
Facebook) is seeded the first time it starts; after that you manage everything from
the web UI. Each rule has:

- **Hosts** — the domains it applies to.
- **Path regex** — optional, e.g. only match `/shorts/`.
- **Exclude query params** — strip tracking junk before caching.
- **Cookies file** — point this at a
  [Netscape-format cookies file](https://github.com/yt-dlp/yt-dlp/wiki/FAQ#how-do-i-pass-cookies-to-yt-dlp)
  for sites that need you logged in (Instagram, for instance). Mount the file into
  the container and give the absolute path here.

### Access control

Access control is always on, so the bot ignores anyone it doesn't know:

- When it's added to a group (or sees a message from a new one) the group shows up
  as **pending**.
- When someone messages it privately, that user shows up as **pending**.

Approve or reject them from the **Access** page. Nothing gets downloaded for a
chat until you've approved it.

## The dashboard

Runs on the port from your config (8080 by default) and asks for the login you set.
It's built to work fine on a phone.

| Page          | What's there                                                    |
|---------------|-----------------------------------------------------------------|
| Home          | Quick stats, the yt-dlp version, and the update button          |
| Downloads     | Full history with status filtering and paging                   |
| Logs          | Live logs (streamed) with search                                |
| Statistics    | Usage numbers that update in real time                          |
| Access        | Approve / reject groups and users                               |
| Filters       | Add, edit and delete URL rules                                  |

## Keeping yt-dlp up to date

Sites like Instagram and TikTok change their internals constantly, and when they
do, yt-dlp breaks until it's updated — cookies stop working, downloads fail, that
sort of thing. When that happens you don't need to rebuild anything: go to the
**Home** page and hit **Update to latest**. It pulls the newest stable yt-dlp,
switches to it immediately (no restart), and shows you what happened.

The binary is stored in the `data` volume, so the update sticks across restarts as
long as you keep that directory. A fresh install grabs a known-good version to
start with.

## Project layout

```
cmd/go-ytdlp-bot/main.go   entry point
internal/
  bot/          Telegram bot logic
  cache/        download cache with TTL
  config/       YAML config loading
  dashboard/    web UI (server, handlers, templates, static)
  database/     SQLite (migrations, access, filters, downloads)
  logger/       zerolog setup + DB writer for the log viewer
  ytdlp/        yt-dlp integration
```

## License

MIT — see [LICENSE](LICENSE).
