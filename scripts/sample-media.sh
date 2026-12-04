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
clip "Movies/Heat (1995)/Heat (1995)-trailer.mkv" 1 640x360
clip "Movies/Heat (1995)/Featurettes/Making of Heat.mkv" 1 640x360
clip "Movies/The.Matrix.1999.1080p.BluRay.x264.mkv" 2 1920x800
clip "Movies/Arrival (2016)/Arrival (2016).mp4" 2 1280x720
clip "Movies/1917 (2019)/1917 (2019).mkv" 2 3840x1600
clip "Shows/The Wire (2002)/Season 01/The Wire - S01E01 - The Target.mkv" 2 1280x720
clip "Shows/The Wire (2002)/Season 01/The Wire - S01E02 - The Detail.mkv" 2 1280x720
clip "Shows/The Wire (2002)/Season 02/The Wire - S02E01 - Ebb Tide.mkv" 2 1280x720
clip "Shows/The Wire (2002)/Specials/Making Of.mkv" 2 640x360
clip "Shows/Planet Earth/Planet.Earth.S01E01.720p.mkv" 2 1280x720

# H.264 video with E-AC-3 audio: browsers can't decode the audio, so only it is converted.
mkdir -p "$OUT/Movies/Dune (2021)"
docker run --rm -u "$(id -u):$(id -g)" -v "$OUT:/out" --entrypoint ffmpeg skein:dev \
  -loglevel error -y -f lavfi -i "testsrc2=duration=14:size=1280x720:rate=24" \
  -f lavfi -i "sine=frequency=440:duration=14" -c:v libx264 -preset ultrafast \
  -c:a eac3 -b:a 192k "/out/Movies/Dune (2021)/Dune (2021).mkv"

still() { # still <relative path> <size>: a sidecar image, as Radarr/Sonarr write
  docker run --rm -u "$(id -u):$(id -g)" -v "$OUT:/out" --entrypoint ffmpeg skein:dev \
    -loglevel error -y -f lavfi -i "testsrc2=size=$2" -frames:v 1 "/out/$1"
}
still "Movies/Heat (1995)/poster.jpg" 1000x1500
still "Shows/The Wire (2002)/poster.jpg" 680x1000
cat > "$OUT/Movies/Heat (1995)/movie.nfo" <<'EOF'
<?xml version="1.0" encoding="utf-8"?>
<movie><title>Heat</title><uniqueid type="tmdb" default="true">949</uniqueid><imdbid>tt0113277</imdbid></movie>
EOF
cat > "$OUT/Shows/The Wire (2002)/tvshow.nfo" <<'EOF'
<?xml version="1.0" encoding="utf-8"?>
<tvshow><title>The Wire</title><tvdbid>79126</tvdbid></tvshow>
EOF
echo "sample media written to $OUT"
