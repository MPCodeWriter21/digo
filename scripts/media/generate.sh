#!/usr/bin/env bash
# Regenerate the README screenshots and the demo video.
#
# Usage:
#   scripts/media/generate.sh           # build, demo tree, screenshots, video
#   scripts/media/generate.sh shots     # screenshots only
#   scripts/media/generate.sh video     # video only
#
# Requirements: Go, VHS (https://github.com/charmbracelet/vhs), ffmpeg, and
# ImageMagick. On Windows, run from Git Bash. The demo tree and intermediate
# files live under tmp/media, which git ignores. Screenshots are written to
# docs/assets/screenshots and are meant to be committed.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$root"

mode="${1:-all}"
build_dir="tmp/media"
out_dir="$build_dir/out"
demo_dir="$build_dir/_demo"
shot_dir="docs/assets/screenshots"
media_dir="docs/assets"
binary="$build_dir/digo.exe"
[ "$(go env GOOS)" = "windows" ] || binary="$build_dir/digo"

need() {
	command -v "$1" >/dev/null 2>&1 || {
		echo "media: missing required tool: $1" >&2
		exit 1
	}
}

need go
need vhs
need ffmpeg
need ffprobe
need magick

mkdir -p "$out_dir" "$shot_dir"

# The tapes run the app from a short drive so the path in the header stays
# readable. subst only exists on Windows; elsewhere the repo path is used as is.
mount_drive=""
mount_root() {
	if [ "$(go env GOOS)" != "windows" ]; then
		return
	fi
	if [ -n "$(subst 2>/dev/null | grep -i '^Q:')" ]; then
		echo "media: drive Q: is already in use" >&2
		exit 1
	fi
	cp scripts/media/config/*.toml "$build_dir/config/" 2>/dev/null || {
		mkdir -p "$build_dir/config"
		cp scripts/media/config/*.toml "$build_dir/config/"
	}
	local target
	target="$(cd "$build_dir" && pwd -W 2>/dev/null || pwd)"
	subst Q: "$target" || {
		echo "media: could not map Q: to $target" >&2
		exit 1
	}
	mount_drive=1
}

unmount_drive() {
	if [ -n "$mount_drive" ]; then
		MSYS_NO_PATHCONV=1 subst Q: /d >/dev/null 2>&1 ||
			subst Q: /d >/dev/null 2>&1 || true
	fi
}
trap unmount_drive EXIT

build() {
	echo "media: building binary"
	go build -trimpath -o "$binary" ./cmd/digo
}

demo() {
	echo "media: generating demo tree"
	go run ./scripts/media/demo -root "$demo_dir"
}

shots() {
	local tapes=()
	while IFS= read -r tape; do
		tapes+=("$tape")
	done < <(find scripts/media/tapes/shots -name '*.tape' | sort)
	if [ "${#tapes[@]}" -eq 0 ]; then
		echo "media: no shot tapes found" >&2
		exit 1
	fi
	for tape in "${tapes[@]}"; do
		echo "media: rendering $tape"
		vhs "$tape"
	done
	echo "media: optimizing screenshots"
	for png in "$shot_dir"/*.png; do
		[ -f "$png" ] || continue
		magick "$png" -strip -define png:compression-level=9 "$png.tmp.png"
		mv "$png.tmp.png" "$png"
	done
}

video() {
	echo "media: rendering video"
	vhs scripts/media/tapes/tour.tape

	local silent="$out_dir/digo-demo-silent.mp4"
	local final="$out_dir/digo-demo.mp4"
	local srt="scripts/media/tour.srt"

	local font_win
	if command -v cygpath >/dev/null 2>&1; then
		font_win="$(cygpath -m "${WINDIR:-C:/Windows}")/Fonts/consola.ttf"
	else
		font_win="${WINDIR:-C:/Windows}/Fonts/consola.ttf"
	fi
	# ffmpeg's filter parser needs the drive colon escaped as \:
	local ff_font="${font_win//:/\\:}"

	local filters=()
	local index=0 start end text capfile
	while IFS='|' read -r start end text; do
		index=$((index + 1))
		capfile="$out_dir/cap-$index.txt"
		printf '%s' "$text" >"$capfile"
		filters+=("drawtext=fontfile='$ff_font':textfile=$capfile:fontsize=22:fontcolor=white:box=1:boxcolor=black@0.85:boxborderw=8:x=(w-text_w)/2:y=h-48:enable='between(t,$start,$end)'")
	done < <(awk '
		BEGIN { RS = ""; FS = "\n" }
		{
			split($2, t, " --> ")
			txt = $3
			for (i = 4; i <= NF; i++) txt = txt " " $i
			print secs(t[1]) "|" secs(t[2]) "|" txt
		}
		function secs(x,  a) {
			gsub(/,/, ".", x)
			split(x, a, ":")
			return a[1] * 3600 + a[2] * 60 + a[3]
		}
	' "$srt")

	if [ "${#filters[@]}" -eq 0 ]; then
		echo "media: no captions parsed from $srt" >&2
		exit 1
	fi

	local vf
	vf="$(IFS=,; echo "${filters[*]}")"

	ffmpeg -hide_banner -loglevel error -y -i "$silent" \
		-vf "$vf" \
		-c:v libx264 -preset slow -crf 22 -pix_fmt yuv420p \
		-movflags +faststart -r 30 "$final"

	# Poster frame for hosts that want a thumbnail.
	ffmpeg -hide_banner -loglevel error -y -ss 2 -i "$final" -frames:v 1 \
		"$out_dir/digo-demo-poster.png"

	# GitHub READMEs strip <video> tags, so the inline playable form is a
	# caption-free looping GIF from the silent capture. 10 fps keeps the
	# timing exact in whole centiseconds; ImageMagick writes correct frame
	# disposal, while ffmpeg's transparency diff ghosts the TUI when the
	# shell prompt returns.
	local gif="$media_dir/digo-demo.gif"
	local frames="$out_dir/gif-frames"
	rm -rf "$frames"
	mkdir -p "$frames"
	ffmpeg -hide_banner -loglevel error -y -i "$silent" \
		-vf "fps=10,scale=1100:-1:flags=lanczos" -start_number 0 \
		"$frames/%04d.png"
	magick "$frames"/*.png -set delay 10 -loop 0 -layers Optimize "$gif"
	rm -rf "$frames"
}

verify() {
	echo "media: verifying outputs"
	local missing=0
	for name in "$@"; do
		if [ ! -s "$name" ]; then
			echo "media: missing or empty: $name" >&2
			missing=1
		fi
	done
	[ "$missing" -eq 0 ] || exit 1

	for png in "$shot_dir"/*.png; do
		[ -f "$png" ] || continue
		local size
		size="$(magick identify -format '%wx%h' "$png")"
		if [ "$size" != "1600x900" ]; then
			echo "media: $png is $size, expected 1600x900" >&2
			exit 1
		fi
	done

	if [ -f "$out_dir/digo-demo.mp4" ]; then
		local seconds
		seconds="$(ffprobe -v error -show_entries format=duration -of csv=p=0 "$out_dir/digo-demo.mp4")"
		echo "media: video duration ${seconds}s"
	fi
	echo "media: done"
}

case "$mode" in
all)
	build
	demo
	mount_root
	shots
	video
	;;
shots)
	build
	demo
	mount_root
	shots
	;;
video)
	build
	demo
	mount_root
	video
	;;
*)
	echo "usage: $0 [all|shots|video]" >&2
	exit 2
	;;
esac

# Every committed screenshot must exist after a full run.
if [ "$mode" = "all" ] || [ "$mode" = "shots" ]; then
	verify "$shot_dir"/*.png
fi
if [ "$mode" = "all" ] || [ "$mode" = "video" ]; then
	verify "$out_dir/digo-demo.mp4" "$media_dir/digo-demo.gif"
fi
