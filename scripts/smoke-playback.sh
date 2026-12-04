#!/bin/sh
# Playback part of the smoke test; smoke.sh runs it with BASE, TOKEN (the
# admin), MOV and HEAT set. Heat is a 3-second H.264/AAC file in Matroska.
J='-H Content-Type:application/json'
say() { printf '\n== %s\n' "$1"; }
auth() { curl -s -H "Authorization: Bearer $TOKEN" "$@"; }
code() { curl -s -o /dev/null -w '%{http_code} ' "$@"; }

# What three different clients might report.
CHROME='{"capabilities":{"profiles":[{"container":"mp4","video":["h264"],"audio":["aac"]},{"container":"matroska","video":["h264"],"audio":["aac"]}],"limits":[{"codec":"h264","maxBitDepth":8}]}}'
NO_MKV='{"capabilities":{"profiles":[{"container":"mp4","video":["h264","hevc"],"audio":["aac","ac3"]}]}}'
VP9_ONLY='{"capabilities":{"profiles":[{"container":"webm","video":["vp9"],"audio":["opus"]}]}}'
plan() { auth $J -d "$2" "$BASE/api/v1/items/$1/playback"; }
SHAPE='{mode,container,mimeType,reasons,url:(.streamUrl!=null)}'

say "PLAYBACK plan: browser with mkv (direct), without mkv (remux), vp9 only (transcode)"
plan $HEAT "$CHROME" | jq -c "$SHAPE"
plan $HEAT "$NO_MKV" | jq -c "$SHAPE"
plan $HEAT "$VP9_ONLY" | jq -c "$SHAPE"
say "plan: unknown item 404, no token 401"
code $J -H "Authorization: Bearer $TOKEN" -d "$CHROME" "$BASE/api/v1/items/00000000-0000-7000-8000-000000000000/playback"
code $J -d "$CHROME" "$BASE/api/v1/items/$HEAT/playback"; echo

URL=$(plan $HEAT "$CHROME" | jq -r .streamUrl)
say "STREAM: range 206 + Content-Range, HEAD length, bearer works, past the end 416"
curl -s -o /dev/null -D - -H "Range: bytes=0-99" "$BASE$URL?api_key=$TOKEN" | grep -iE '^(HTTP|content-range|content-type|accept-ranges)' | tr -d '\r'
curl -sI "$BASE$URL?api_key=$TOKEN" | grep -iE '^(HTTP|content-length)' | tr -d '\r'
code -H "Authorization: Bearer $TOKEN" "$BASE$URL"
code -H "Range: bytes=999999999-" "$BASE$URL?api_key=$TOKEN"; echo
say "STREAM auth: no token 401, api_key refused off the stream route (401 401)"
code "$BASE$URL"
code "$BASE/api/v1/items/$HEAT?api_key=$TOKEN"
code -X POST $J -d "$CHROME" "$BASE/api/v1/items/$HEAT/playback?api_key=$TOKEN"; echo

say "EXTRA: a trailer plans and streams like any file"
XID=$(auth "$BASE/api/v1/items/$HEAT/extras" | jq -r '.[0].id')
plan $XID "$CHROME" | jq -c "$SHAPE"
code "$BASE/api/v1/items/$XID/stream?api_key=$TOKEN"
say "extra progress is accepted and keeps nothing (200)"
code $J -H "Authorization: Bearer $TOKEN" -d '{"positionMs":500}' "$BASE/api/v1/items/$XID/progress"; echo

say "PROGRESS: early stop keeps nothing; 93% marks watched once; resume list stays empty"
auth $J -d '{"positionMs":1000}' $BASE/api/v1/items/$HEAT/progress | jq -c '{played,playCount,positionMs}'
auth $J -d '{"positionMs":2800}' $BASE/api/v1/items/$HEAT/progress | jq -c '{played,playCount,positionMs}'
auth $J -d '{"positionMs":2900}' $BASE/api/v1/items/$HEAT/progress | jq -c '{played,playCount,positionMs}'
auth "$BASE/api/v1/items/resume" | jq -c '.total'
say "progress: negative position 400, unknown item 404"
code $J -H "Authorization: Bearer $TOKEN" -d '{"positionMs":-1}' "$BASE/api/v1/items/$HEAT/progress"
code $J -H "Authorization: Bearer $TOKEN" -d '{"positionMs":5}' "$BASE/api/v1/items/00000000-0000-7000-8000-000000000000/progress"; echo
auth -X DELETE $BASE/api/v1/items/$HEAT/played >/dev/null
