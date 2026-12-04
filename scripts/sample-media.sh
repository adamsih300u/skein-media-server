#!/bin/sh
# Generates tiny test videos in Plex/Jellyfin-style folders under $1
# (default data/media). Uses ffmpeg from the skein:dev image, so the host
# needs only Docker.
set -eu
OUT=${1:-data/media}
mkdir -p "$OUT"
OUT=$(cd "$OUT" && pwd)

clip() { # clip <relative path> <seconds> <size>
  mkdir -p "$OUT/$(dirname "$1")"
  docker run --rm -u "$(id -u):$(id -g)" -v "$OUT:/out" --entrypoint ffmpeg skein:dev \
    -loglevel error -y -f lavfi -i "testsrc2=duration=$2:size=$3:rate=24" \
    -f lavfi -i "sine=frequency=440:duration=$2" -c:v libx264 -preset ultrafast \
    -c:a aac -metadata:s:a:0 language=eng "/out/$1"
}

clip "Movies/Heat (1995)/Heat (1995).mkv" 3 1920x1080
clip "Movies/The.Matrix.1999.1080p.BluRay.x264.mkv" 2 1920x800
clip "Movies/Arrival (2016)/Arrival (2016).mp4" 2 1280x720
clip "Movies/1917 (2019)/1917 (2019).mkv" 2 3840x1600
clip "Shows/The Wire (2002)/Season 01/The Wire - S01E01 - The Target.mkv" 2 1280x720
clip "Shows/The Wire (2002)/Season 01/The Wire - S01E02 - The Detail.mkv" 2 1280x720
clip "Shows/The Wire (2002)/Season 02/The Wire - S02E01 - Ebb Tide.mkv" 2 1280x720
clip "Shows/The Wire (2002)/Specials/Making Of.mkv" 2 640x360
clip "Shows/Planet Earth/Planet.Earth.S01E01.720p.mkv" 2 1280x720
echo "sample media written to $OUT"
