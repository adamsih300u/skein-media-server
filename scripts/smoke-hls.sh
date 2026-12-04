#!/bin/sh
# HLS part of the smoke test; smoke.sh runs it with BASE, TOKEN (the admin)
# and OUT (scratch). Dune has H.264 video and E-AC-3 audio in Matroska, so
# a Chrome-like client needs the video copied and only the audio converted.
J='-H Content-Type:application/json'
say() { printf '\n== %s\n' "$1"; }
auth() { curl -s -H "Authorization: Bearer $TOKEN" "$@"; }
code() { curl -s -o /dev/null -w '%{http_code} ' "$@"; }
CHROME='{"capabilities":{"profiles":[{"container":"mp4","video":["h264"],"audio":["aac"]},{"container":"matroska","video":["h264"],"audio":["aac"]}],"limits":[{"codec":"h264","maxBitDepth":8}]}}'

DUNE=$(auth "$BASE/api/v1/items?libraryId=$MOV&search=dune" | jq -r '.items[0].id')
say "HLS plan: E-AC-3 + H.264 is remux, video copied, audio converted, with a playlist URL"
PLAN=$(auth $J -d "$CHROME" "$BASE/api/v1/items/$DUNE/playback")
echo "$PLAN" | jq -c '{mode,video,audio,reasons,hls:(.hlsUrl!=null),direct:(.streamUrl!=null)}'
URL=$(echo "$PLAN" | jq -r .hlsUrl)
DIR=${URL%/index.m3u8}

say "playlist, init segment and first segment fetch (200 200 200)"
mkdir -p "$OUT/hls"
auth -o "$OUT/hls/index.m3u8" -w '%{http_code} ' "$BASE$URL"
auth -o "$OUT/hls/init.mp4" -w '%{http_code} ' "$BASE$DIR/init.mp4"
auth -o "$OUT/hls/seg00000.m4s" -w '%{http_code}\n' "$BASE$DIR/seg00000.m4s"
head -c 7 "$OUT/hls/index.m3u8"; echo

say "ffprobe of the output: video stays h264, audio becomes aac (h264 aac)"
cat "$OUT/hls/init.mp4" "$OUT/hls/seg00000.m4s" > "$OUT/hls/probe.mp4"
for T in v a; do
  docker run --rm -v "$(cd "$OUT/hls" && pwd):/h:ro" --entrypoint ffprobe skein:dev \
    -v error -select_streams "$T:0" -show_entries stream=codec_name -of csv=p=0 /h/probe.mp4 | tr '\n' ' '
done; echo
rm -rf "$OUT/hls"

say "HLS access: api_key works (200), no token 401, bad name 404, other item 404"
code "$BASE$URL?api_key=$TOKEN"
code "$BASE$URL"
code -H "Authorization: Bearer $TOKEN" "$BASE$DIR/../../x/index.m3u8"
code -H "Authorization: Bearer $TOKEN" "$BASE$DIR/passwd"
code -H "Authorization: Bearer $TOKEN" "$BASE/api/v1/items/$HEAT/hls/${DIR##*/}/index.m3u8"; echo

say "HLS isolation: a user with no libraries can't reach the item or its session (404 404)"
auth $J -d '{"name":"nolibs","password":"duckling-99","allLibraries":false,"libraries":[]}' $BASE/api/v1/users >/dev/null
NT=$(curl -s $J -d '{"username":"nolibs","password":"duckling-99","deviceId":"nolibs-web"}' $BASE/api/v1/auth/login | jq -r .token)
code -H "Authorization: Bearer $NT" "$BASE$URL"
code -H "Authorization: Bearer $NT" $J -d "$CHROME" "$BASE/api/v1/items/$DUNE/playback"; echo
