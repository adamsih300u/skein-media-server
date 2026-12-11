# 0044. Workers dial in with an admin key and hold one connection

- Status: Accepted (key location superseded by 0063)
- Date: 2026-12-09

## Context
ADR 0042 had the api process call each worker at an advertised URL. ADR 0043 had the worker report over HTTP, but the api process still needed a route to the worker. A worker on a k8s pod or behind NAT cannot offer one. Each worker also needed a secret and a unique name set by hand.

## Decision
- A worker needs two settings: `SKEIN_API_URL` (where the server is) and `SKEIN_API_KEY` (a worker key). Nothing else.
- The admin makes the key in Admin > Workers. It is an API key with the scope `worker`, owned by an admin. Revoking it disconnects the worker.
- The worker opens one WebSocket to `/cluster/v1/connect` on the server, with the key as a bearer token. It listens on no port and opens no database.
- HTTP/2 runs over that WebSocket with the server as the client. The server sends its requests down the connection: start a session, fetch a segment, read load, push settings. The worker answers with the same handler as before.
- The server asks for the worker's load every 5 seconds. A worker that does not answer is dropped at once. A worker that drops reconnects after 1 to 30 seconds.
- The server pushes the admin's transcode settings (look-ahead, encoder) when the worker joins and when they change.
- The worker offers its host name. The server makes it unique by adding a number.
- The server holds workers and sessions in memory. Migration 0039 drops the tables of ADR 0042.
- Libraries: `github.com/coder/websocket` (ISC) and `golang.org/x/net/http2` (BSD-3). Both work with AGPL-3.0.

## Consequences
- A worker runs anywhere that can reach the server over HTTP or HTTPS. A pod, a LAN host and a host behind NAT work the same way.
- Workers reach the server through a reverse proxy only if it passes WebSocket upgrades. Contour needs `enableWebsockets: true` on the route. The LAN address needs nothing.
- A session belongs to the connection. If the worker drops, the player gets a 502 and starts the video again on another worker.
- With several api processes, a worker connects to one of them. A segment request that reaches another process finds no session and fails. Run one api process, or pin players to a process, until a shared session table is built.
- The Workers page lists connected workers only. There is no history of past workers.
- ADRs 0042 and 0043 are superseded for transport, reporting and naming. Worker choice by load, the Devbox as a candidate, and failover to another worker stand.
