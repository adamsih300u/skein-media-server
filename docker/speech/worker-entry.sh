#!/bin/sh
# Entrypoint of the `speech` image (ADR 0050): runs the speech engine beside
# the worker. The engine restarts if it stops. The worker is the main process.
set -u
(while :; do python3.12 /opt/speech/server.py; sleep 2; done) &
exec skein "$@"
