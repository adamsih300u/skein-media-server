#!/bin/sh
# Prints the server version (ADR 0062) from the newest server/vX.Y.Z tag:
# 0.6.0 on the tag, 0.6.0-3-gabc1234 after it, plus -dirty for local edits.
# With no tag it prints 0.0.0-<hash>, so a build is never taken for a release.
set -eu
if d=$(git describe --tags --match 'server/v*' --long --dirty 2>/dev/null); then
  d=${d#server/v}
  case "$d" in
    *-0-g[0-9a-f]*) base=${d%%-0-g*}; rest=${d#"$base"-0-g}; case "$rest" in *-dirty) echo "$base-dirty" ;; *) echo "$base" ;; esac ;;
    *) echo "$d" ;;
  esac
else
  echo "0.0.0-$(git describe --always --dirty 2>/dev/null || echo dev)"
fi
