#!/bin/sh
# End-to-end smoke test against a fresh Skein (empty database) on $BASE,
# with media from scripts/sample-media.sh mounted at /media. Needs curl + jq.
BASE=${BASE:-http://localhost:18096}
OUT=${SMOKE_OUT:-${SKEIN_DATA:-data/smoke}}  # scratch files
J='-H Content-Type:application/json'
say() { printf '\n== %s\n' "$1"; }

say "setup state"
curl -s $BASE/api/v1/setup
say "protected without token"
curl -s -o /dev/null -w '%{http_code}\n' $BASE/api/v1/libraries
say "setup code: from SETUP_CODE, the data folder, or the container log"
CODE=${SETUP_CODE:-$(cat "${SKEIN_DATA:-data/smoke}/config/setup-code" 2>/dev/null)}
[ -n "$CODE" ] || CODE=$(docker compose -p "${SMOKE_PROJECT:-skein-smoke}" logs skein 2>/dev/null | grep -o 'setup_code=[A-Z0-9-]*' | tail -1 | cut -d= -f2)
echo "code len ${#CODE}"
say "setup without / with a wrong code (expect 403 403)"
curl -s -o /dev/null -w '%{http_code} ' $J -d '{"username":"captain","password":"goose-gander-1","setupCode":""}' $BASE/api/v1/setup
curl -s -o /dev/null -w '%{http_code}\n' $J -d '{"username":"captain","password":"goose-gander-1","setupCode":"AAAA-BBBB-CCCC-DDDD"}' $BASE/api/v1/setup
say "complete setup"
TOKEN=$(curl -s $J -d "{\"username\":\"captain\",\"password\":\"goose-gander-1\",\"deviceId\":\"smoke\",\"setupCode\":\"$CODE\"}" $BASE/api/v1/setup | jq -r .token)
echo "token len ${#TOKEN}"
say "setup again (expect 409)"
curl -s -o /dev/null -w '%{http_code}\n' $J -d "{\"username\":\"x\",\"password\":\"yyyyyyyy\",\"setupCode\":\"$CODE\"}" $BASE/api/v1/setup
say "bad login (expect 401)"
curl -s -o /dev/null -w '%{http_code}\n' $J -d '{"username":"captain","password":"nope"}' $BASE/api/v1/auth/login
auth() { curl -s -H "Authorization: Bearer $TOKEN" "$@"; }
say "me"
auth $BASE/api/v1/users/me
say "create libraries"
auth $J -d '{"name":"Movies","kind":"movies","paths":["/media/Movies"]}' $BASE/api/v1/libraries | jq -c '{name,kind,scan}'
auth $J -d '{"name":"Shows","kind":"shows","paths":["/media/Shows"]}' $BASE/api/v1/libraries | jq -c '{name,kind,scan}'
say "bad library (expect 400)"
auth -o /dev/null -w '%{http_code}\n' $J -d '{"name":"x","kind":"movies","paths":["relative"]}' $BASE/api/v1/libraries
sleep 4
say "libraries after scan"
auth $BASE/api/v1/libraries | jq -c '.[] | {name,itemCount,scan}'
MOV=$(auth $BASE/api/v1/libraries | jq -r '.[] | select(.kind=="movies") | .id')
SHOWS=$(auth $BASE/api/v1/libraries | jq -r '.[] | select(.kind=="shows") | .id')
say "movies"
auth "$BASE/api/v1/items?libraryId=$MOV&sort=year" | jq -c '.total, (.items[] | [.name,.year,.width,.height,.durationMs])'
say "series"
auth "$BASE/api/v1/items?libraryId=$SHOWS" | jq -c '.items[] | [.name,.year,.childCount]'
WIRE=$(auth "$BASE/api/v1/items?libraryId=$SHOWS&search=wire" | jq -r '.items[0].id')
say "wire seasons"
auth "$BASE/api/v1/items?parentId=$WIRE&sort=index" | jq -c '.items[] | [.name,.indexNumber,.childCount]'
say "wire episodes (seriesId, kinds)"
auth "$BASE/api/v1/items?seriesId=$WIRE&kinds=episode&sort=index" | jq -c '.items[] | [.parentIndexNumber,.indexNumber,.name]'
EP=$(auth "$BASE/api/v1/items?seriesId=$WIRE&kinds=episode&sort=index&limit=1" | jq -r '.items[0].id')
say "episode detail"
auth "$BASE/api/v1/items/$EP" | jq -c '{name,container,sizeBytes,path,streams:[.streams[]|{type,codec,width,language}]}'
say "rescan (expect probed 0)"
auth -o /dev/null -w '%{http_code}\n' -X POST $BASE/api/v1/libraries/$SHOWS/scan
sleep 3
auth $BASE/api/v1/libraries | jq -c '.[] | {name,scan}'

say "JELLYFIN: authenticate by name"
JF='X-Emby-Authorization: MediaBrowser Client="Smoke", Device="curl", DeviceId="jf-smoke", Version="1.0"'
JT=$(curl -s -H "$JF" $J -d '{"Username":"captain","Pw":"goose-gander-1"}' $BASE/Users/AuthenticateByName | jq -r .AccessToken)
jf() { curl -s -H "X-Emby-Token: $JT" "$@"; }
say "jf Users/Me"
jf $BASE/Users/Me | jq -c '{Name,Id,Policy:{IsAdministrator:.Policy.IsAdministrator}}'
say "jf UserViews"
jf $BASE/UserViews | jq -c '.TotalRecordCount, (.Items[] | [.Name,.Type,.CollectionType,.Id])'
JMOV=$(jf $BASE/UserViews | jq -r '.Items[] | select(.CollectionType=="movies") | .Id')
JSHOWS=$(jf $BASE/UserViews | jq -r '.Items[] | select(.CollectionType=="tvshows") | .Id')
say "jf Items?ParentId=movies&SortBy=ProductionYear (camelCase params)"
jf "$BASE/Items?parentId=$JMOV&sortBy=ProductionYear&sortOrder=Descending" | jq -c '.TotalRecordCount, (.Items[] | [.Name,.ProductionYear,.RunTimeTicks,.Type])'
say "jf Items recursive Series"
jf "$BASE/Items?ParentId=$JSHOWS&Recursive=true&IncludeItemTypes=Series" | jq -c '.Items[] | [.Name,.Id]'
JWIRE=$(jf "$BASE/Items?ParentId=$JSHOWS&SearchTerm=wire&IncludeItemTypes=Series&Recursive=true" | jq -r '.Items[0].Id')
say "jf Shows/{id}/Seasons"
jf "$BASE/Shows/$JWIRE/Seasons" | jq -c '.Items[] | [.Name,.IndexNumber,.SeriesName]'
JS1=$(jf "$BASE/Shows/$JWIRE/Seasons" | jq -r '.Items[] | select(.IndexNumber==1) | .Id')
say "jf Shows/{id}/Episodes?SeasonId"
jf "$BASE/Shows/$JWIRE/Episodes?SeasonId=$JS1" | jq -c '.Items[] | [.SeriesName,.SeasonName,.ParentIndexNumber,.IndexNumber,.Name]'
say "jf Items/Latest (array)"
jf "$BASE/Users/x/Items/Latest?ParentId=$JMOV&Limit=2" | jq -c 'type, length'
say "jf item by id (uppercase path + dashed id)"
DASHED=$(echo $JWIRE | sed -E 's/(.{8})(.{4})(.{4})(.{4})(.{12})/\1-\2-\3-\4-\5/')
jf "$BASE/USERS/x/ITEMS/$DASHED" | jq -c '[.Name,.Type,.IsFolder]'
say "jf api_key query + no token"
curl -s -o /dev/null -w '%{http_code} ' "$BASE/Items?api_key=$JT"
curl -s -o /dev/null -w '%{http_code}\n' "$BASE/Items"

say "ARTWORK: provider status (no key text)"
curl -s $BASE/api/v1/system/info | jq -c '.providers'
HEAT=$(auth "$BASE/api/v1/items?libraryId=$MOV&search=heat" | jq -r '.items[0].id')
say "heat imageTags (sidecar poster)"
auth "$BASE/api/v1/items/$HEAT" | jq -c '.imageTags'
TAG=$(auth "$BASE/api/v1/items/$HEAT" | jq -r '.imageTags.primary')
IMG="$BASE/api/v1/items/$HEAT/images/primary?maxWidth=300&tag=$TAG"
say "native image: first (miss), second (hit), If-None-Match (304)"
curl -s -o "$OUT/a.jpg" -D - "$IMG" | grep -iE '^(HTTP|content-type|etag|cache-control|x-skein-image)' | tr -d '\r'
curl -s -o /dev/null -D - "$IMG" | grep -iE '^x-skein-image' | tr -d '\r'
ETAG=$(curl -s -o /dev/null -D - "$IMG" | grep -i '^etag' | cut -d' ' -f2 | tr -d '\r')
curl -s -o /dev/null -w '%{http_code}\n' -H "If-None-Match: $ETAG" "$IMG"
say "jellyfin image: same bytes, same ETag"
JHEAT=$(echo $HEAT | tr -d -)
curl -s -o "$OUT/b.jpg" -D - "$BASE/Items/$JHEAT/Images/Primary?maxWidth=300&tag=$TAG" | grep -iE '^(HTTP|etag|x-skein-image)' | tr -d '\r'
cmp -s "$OUT/a.jpg" "$OUT/b.jpg" && echo "identical bytes" || echo "BYTES DIFFER"
say "jellyfin BaseItemDto ImageTags"
jf "$BASE/Items/$JHEAT" | jq -c '{ImageTags,BackdropImageTags}'
say "missing image (expect 404)"
curl -s -o /dev/null -w "%{http_code}\n" "$BASE/api/v1/items/00000000-0000-7000-8000-000000000000/images/primary?maxWidth=300"
say "EXTRAS: native list (trailer first); movie total stays 4; Jellyfin counts, routes, item by id"
auth "$BASE/api/v1/items/$HEAT/extras" | jq -c '[.[] | [.kind,.name]]'
auth "$BASE/api/v1/items?libraryId=$MOV" | jq -c '.total'
jf "$BASE/Items/$JHEAT" | jq -c '[.LocalTrailerCount,.SpecialFeatureCount]'
jf "$BASE/Items/$JHEAT/LocalTrailers" | jq -c '[.[] | [.Type,.ExtraType,.Name]]'
jf "$BASE/Items/$JHEAT/SpecialFeatures" | jq -c '[.[] | [.Type,.ExtraType,.Name]]'
XID=$(auth "$BASE/api/v1/items/$HEAT/extras" | jq -r '.[0].id' | tr -d -)
jf "$BASE/Items/$XID" | jq -c '[.Type,.ExtraType]'
say "options: unknown key (400), media store on read-only /media (409), valid patch (200)"
auth -o /dev/null -w '%{http_code}\n' -X PATCH $J -d '{"bogus":true}' $BASE/api/v1/libraries/$MOV/options
auth -X PATCH $J -d '{"imageStore":"media"}' -w ' %{http_code}\n' $BASE/api/v1/libraries/$MOV/options
auth -X PATCH $J -d '{"language":"en-US"}' $BASE/api/v1/libraries/$MOV/options | jq -c .
say "refresh art (202)"
auth -o /dev/null -w '%{http_code}\n' -X POST "$BASE/api/v1/libraries/$MOV/refresh-art?force=true"

export BASE TOKEN MOV SHOWS WIRE HEAT EP JT JWIRE JHEAT OUT
"$(dirname "$0")/smoke-playback.sh"
"$(dirname "$0")/smoke-hls.sh"
"$(dirname "$0")/smoke-users.sh"
