# Media generation

The screenshots in `docs/assets/screenshots` and the demo video are generated
from a reproducible demo tree so they stay consistent and contain no private
user data. The showcase project is a pinned public checkout of Tigo; synthetic
extras exercise duplicates, temp files, and statistics. Nothing here ships with
the binary; this directory only feeds the README.

## Requirements

- Go 1.27 or newer.
- Network access: the generator downloads Tigo at a pinned commit.
- [VHS](https://github.com/charmbracelet/vhs) 2.0 or newer, with `ttyd` and
  `ffmpeg` reachable as VHS requires.
- `ffmpeg` and `ffprobe` on `PATH` for the video and poster frame.
- ImageMagick 7 (`magick`) for PNG optimization and size checks.
- On Windows: Git Bash, and permission to create a temporary `subst` drive
  (`Q:`) so paths in the captures stay short and readable.

## Layout

```
scripts/media/
  generate.sh        build, demo tree, captures, video, verification
  tour.srt           caption text and timings for the video
  demo/main.go       creates the demo tree
  config/*.toml      one isolated config per captured theme
  tapes/tour.tape    the video tape
  tapes/shots/*.tape one tape per committed screenshot
  README.md          this file
```

## Usage

```bash
scripts/media/generate.sh           # everything
scripts/media/generate.sh shots     # screenshots only
scripts/media/generate.sh video     # video only
```

Outputs:

- `docs/assets/screenshots/*.png` — committed, 1600x900, one per tape in
  `tapes/shots`.
- `docs/assets/digo-demo.gif` — committed, 1100x619, 10 fps, caption-free
  looping preview embedded inline in the README. GitHub READMEs cannot embed
  a video player.
- `tmp/media/out/digo-demo.mp4` — 30 fps H.264 with burned-in captions, kept
  out of git; publish it as a release asset and link the GIF to it.
- `tmp/media/out/digo-demo-poster.png` — first-frame poster for the video host.
- `tmp/media/_demo/` — the demo tree, recreated on every run.

`tmp/` is gitignored. The script stops if an expected screenshot is missing or
is not 1600x900.

## How it works

1. `go build` puts the binary in `tmp/media`, and `demo/main.go` recreates the
   tree with fixed modification times (`2026-11-30T14:05:00Z`) so the captures
   are reproducible: duplicate groups, temp and backup files, empty files and
   directories, mixed extensions, the real Tigo sources, and placeholder
   images.
2. On Windows the script maps `Q:` to `tmp/media`, so the header shows
   `Q:\_demo` instead of a long absolute path. The tree is named `_demo` so
   the Go module walk skips it. The drive is unmapped on exit.
3. Each tape sets `Set Theme` to the background color of the palette it
   captures, so the terminal frame matches the theme and no foreign border
   shows. Screenshots use `Padding 0`.
4. `ffmpeg` burns the captions from `tour.srt` with `drawtext` into the video.
   `subtitles`/`libass` cannot open files reliably on this Windows build, so
   the script parses the SRT itself and emits one `drawtext` filter per cue.
5. The inline GIF comes from the silent capture, so it has no captions.
   `ffmpeg` extracts 10 fps frames and ImageMagick assembles them; ffmpeg's
   own GIF muxer leaves ghosts when the TUI exits to the shell.

## Showcase project

`projects/tigo` is [Tigo](https://github.com/MPCodeWriter21/Tigo), MIT licensed,
downloaded at commit `654a9827b28a300c1be7184bf456bf727530dd7d`. Its LICENSE file
stays in the generated tree. Bump `tigoCommit` in `demo/main.go` to move the
showcase to a newer commit.

## Adding or changing a capture

- Add a tape under `tapes/shots/`, name its `Screenshot` after the theme and
  screen (for example `stats-nord.png`), and set `Set Theme` to that palette's
  background.
- Add a config in `config/` only when the capture needs non-default settings;
  each file sets the theme name and is otherwise identical to `base.toml`.
- Re-run `scripts/media/generate.sh shots` and review the new PNG.

The tapes type Digo's keys with `Type "..."`, wait on screen text with
`Wait+Screen`, and quit with `Type "q"`. Keep the `Hide`/`Show` wrapper so the
command line does not appear in the capture.
