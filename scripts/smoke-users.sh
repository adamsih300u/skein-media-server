#!/bin/sh
# Multi-user part of the smoke test; smoke.sh runs it with BASE, TOKEN (the
# admin), MOV, SHOWS, WIRE, HEAT, JT (admin's Jellyfin token), JWIRE, JHEAT set.
J='-H Content-Type:application/json'
say() { printf '\n== %s\n' "$1"; }
auth() { curl -s -H "Authorization: Bearer $TOKEN" "$@"; }
code() { curl -s -o /dev/null -w '%{http_code} ' "$@"; }
JF='X-Emby-Authorization: MediaBrowser Client="Smoke", Device="curl", DeviceId="jf-kid", Version="1.0"'

say "HEADERS: /web/ has CSP + framing ban, JSON has nosniff"
curl -sI $BASE/web/ | grep -iE '^(content-security-policy|x-frame-options|x-content-type-options|referrer-policy)' | cut -c1-60 | tr -d '\r'
curl -sI $BASE/api/v1/system/info | grep -ic '^x-content-type-options: nosniff'

say "USERS: create kid with Movies only (201), duplicate (409)"
KIDID=$(auth $J -d "{\"name\":\"kid\",\"password\":\"duckling-99\",\"allLibraries\":false,\"libraries\":[\"$MOV\"]}" $BASE/api/v1/users | jq -r .id)
echo "kid id len ${#KIDID}"
auth -o /dev/null -w '%{http_code}\n' $J -d '{"name":"KID","password":"duckling-99"}' $BASE/api/v1/users
KT=$(curl -s $J -d '{"username":"kid","password":"duckling-99","deviceId":"kid-web"}' $BASE/api/v1/auth/login | jq -r .token)
kid() { curl -s -H "Authorization: Bearer $KT" "$@"; }
say "kid is not admin: list users, patch, scan (expect 403 403 403)"
code -H "Authorization: Bearer $KT" $BASE/api/v1/users
code -H "Authorization: Bearer $KT" -X PATCH $J -d '{"isAdmin":true}' $BASE/api/v1/users/$KIDID
code -H "Authorization: Bearer $KT" -X POST $BASE/api/v1/libraries/$MOV/scan; echo

say "ACCESS native: kid sees 1 library, no shows, wire = 404, search wire = 0"
kid $BASE/api/v1/libraries | jq -c '[.[].name]'
kid "$BASE/api/v1/items?libraryId=$SHOWS" | jq -c .total
code -H "Authorization: Bearer $KT" $BASE/api/v1/items/$WIRE
kid "$BASE/api/v1/items?search=wire&kinds=series,episode" | jq -c .total
say "ACCESS playback: kid's plan, stream and progress for a Wire episode (expect 404 404 404)"
code -H "Authorization: Bearer $KT" $J -d '{"capabilities":{"profiles":[]}}' "$BASE/api/v1/items/$EP/playback"
code "$BASE/api/v1/items/$EP/stream?api_key=$KT"
code -H "Authorization: Bearer $KT" $J -d '{"positionMs":1000}' "$BASE/api/v1/items/$EP/progress"; echo
say "ACCESS jellyfin: views, wire 404, episodes 0, latest only movies, other user 403"
KJT=$(curl -s -H "$JF" $J -d '{"Username":"kid","Pw":"duckling-99"}' $BASE/Users/AuthenticateByName | jq -r .AccessToken)
kjf() { curl -s -H "X-Emby-Token: $KJT" "$@"; }
KJID=$(kjf $BASE/Users/Me | jq -r .Id)
kjf $BASE/UserViews | jq -c '[.Items[].Name]'
code -H "X-Emby-Token: $KJT" $BASE/Items/$JWIRE
kjf "$BASE/Shows/$JWIRE/Episodes" | jq -c .TotalRecordCount
kjf "$BASE/Items/Latest?Limit=50" | jq -c '[.[].Type] | unique'
CAPJF=$(curl -s -H "X-Emby-Token: $JT" $BASE/Users/Me | jq -r .Id)
code -H "X-Emby-Token: $KJT" $BASE/Users/$CAPJF
kjf $BASE/Users/Me | jq -c '.Policy | {EnableAllFolders, n: (.EnabledFolders|length)}'

say "WATCH STATE: admin marks Heat watched; kid still unwatched; kid marks via Jellyfin"
auth -X PUT $BASE/api/v1/items/$HEAT/played | jq -c '{played,playCount}'
kid $BASE/api/v1/items/$HEAT | jq -c '.userData.played'
curl -s -X POST -H "X-Emby-Token: $KJT" $BASE/Users/$KJID/PlayedItems/$JHEAT | jq -c '{Played,PlayCount}'
say "admin unmarks; kid keeps hers; kid can't write admin's data (403)"
auth -X DELETE $BASE/api/v1/items/$HEAT/played | jq -c .played
kjf "$BASE/Items/$JHEAT" | jq -c .UserData.Played
code -X POST -H "X-Emby-Token: $KJT" $BASE/Users/$CAPJF/PlayedItems/$JHEAT
code -X POST -H "X-Emby-Token: $KJT" $BASE/UserPlayedItems/$JWIRE; echo "(hidden item: 404)"
say "favorites + filters: kid favorites Heat; IsFavorite kid=1 admin=0"
curl -s -X POST -H "X-Emby-Token: $KJT" $BASE/UserFavoriteItems/$JHEAT | jq -c .IsFavorite
kjf "$BASE/Items?Recursive=true&IncludeItemTypes=Movie&Filters=IsFavorite" | jq -c .TotalRecordCount
curl -s -H "X-Emby-Token: $JT" "$BASE/Items?Recursive=true&IncludeItemTypes=Movie&Filters=IsFavorite" | jq -c .TotalRecordCount
say "series roll-up: admin marks Wire watched, then season 1 unwatched"
auth -X PUT $BASE/api/v1/items/$WIRE/played | jq -c '{played,unplayedCount}'
S1=$(auth "$BASE/api/v1/items?parentId=$WIRE" | jq -r '.items[] | select(.indexNumber==1) | .id')
auth -X DELETE $BASE/api/v1/items/$S1/played | jq -c '{played,unplayedCount}'
auth "$BASE/api/v1/items?libraryId=$SHOWS" | jq -c '.items[] | select(.id=="'$WIRE'") | .userData | {played,unplayedCount}'
curl -s -H "X-Emby-Token: $JT" "$BASE/Items?ParentId=$JWIRE&IsPlayed=false" | jq -c '[.Items[].Name]'

say "LAST ADMIN: demote and disable self (expect 409 409)"
CAPID=$(auth $BASE/api/v1/users/me | jq -r .id)
auth -o /dev/null -w '%{http_code} ' -X PATCH $J -d '{"isAdmin":false}' $BASE/api/v1/users/$CAPID
auth -o /dev/null -w '%{http_code}\n' -X PATCH $J -d '{"disabled":true}' $BASE/api/v1/users/$CAPID

say "REVOCATION: disable kid -> both her tokens 401; login 403"
auth -X PATCH $J -d '{"disabled":true}' $BASE/api/v1/users/$KIDID | jq -c '{name,disabled}'
code -H "Authorization: Bearer $KT" $BASE/api/v1/libraries
code -H "X-Emby-Token: $KJT" $BASE/UserViews
code $J -d '{"username":"kid","password":"duckling-99"}' $BASE/api/v1/auth/login; echo
auth -X PATCH $J -d '{"disabled":false}' $BASE/api/v1/users/$KIDID | jq -c '{name,disabled}'
say "password change: admin's web token survives, Jellyfin token ends"
auth -o /dev/null -w '%{http_code} ' -X PUT $J -d '{"currentPassword":"goose-gander-1","newPassword":"goose-gander-2"}' $BASE/api/v1/account/password
code -H "Authorization: Bearer $TOKEN" $BASE/api/v1/users/me
code -H "X-Emby-Token: $JT" $BASE/Users/Me; echo

say "THROTTLE: 10 bad logins for kid, then 429 with Retry-After (native + Jellyfin)"
i=0; while [ $i -lt 10 ]; do code $J -d '{"username":"kid","password":"wrong"}' $BASE/api/v1/auth/login >/dev/null; i=$((i+1)); done
curl -s -D - -o /dev/null $J -d '{"username":"kid","password":"duckling-99"}' $BASE/api/v1/auth/login | grep -iE '^(HTTP|retry-after)' | tr -d '\r'
curl -s -o /dev/null -w '%{http_code}\n' -H "$JF" $J -d '{"Username":"kid","Pw":"duckling-99"}' $BASE/Users/AuthenticateByName
say "other account from the same address still signs in (200)"
code $J -d '{"username":"captain","password":"goose-gander-2"}' $BASE/api/v1/auth/login; echo
say "delete kid (204), her data goes with her"
auth -o /dev/null -w '%{http_code}\n' -X DELETE $BASE/api/v1/users/$KIDID
