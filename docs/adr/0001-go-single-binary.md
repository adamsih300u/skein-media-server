# 0001. Go, one static binary, role flags

- Status: Accepted
- Date: 2026-12-06

## Context
Skein must run as one container on a NAS and as separately scaled services on Kubernetes.

## Decision
Write the server in Go with pgx, sqlc and oapi-codegen, no cgo. Ship one image with the web client bundled and role flags to split services.

## Consequences
Simple deploys and cross-compiling. ffmpeg stays an external process. Scale-out (NATS, Valkey, workers) is added later behind the same binary.
