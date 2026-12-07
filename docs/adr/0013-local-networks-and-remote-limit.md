# 0013. Local networks and a per-stream limit for everyone else

- Status: Accepted
- Date: 2026-12-07

## Context
Admins need to limit what viewers away from home pull, without touching what
viewers at home get. That needs a definition of "home". Container and cluster
networking can hide a client's address, and clients cannot be trusted to say
where they are.

## Decision
The server decides, from the client's address. Admins set two things, stored in
the database: the networks that count as local (default: the private and
link-local ranges) and a per-stream bitrate limit for all other addresses
(default: none). Loopback is always local.

- The address is the TCP peer, or `X-Forwarded-For` from a proxy listed in
  `SKEIN_TRUSTED_PROXIES`.
- A file over the limit is converted to fit it, in every API. A remote request
  for the file as it is gets refused (video) or converted (music).
- The reason shown to the viewer uses the existing reason shape, so shipped
  clients need no update.
- The settings screen shows the address the server sees for the admin, and
  warns when a proxy header arrives from an untrusted peer.

## Consequences
- A reverse proxy that is not listed as trusted makes every viewer look local.
- A network that rewrites source addresses (some container and ingress setups)
  does the same; the settings screen is how an admin notices.
- VPN ranges outside the private ones, such as 100.64.0.0/10, are remote until
  added.
- The limit is judged when playback is planned: a conversion already running
  keeps its quality if the viewer changes networks.
- Not covered: a total upload budget shared by all streams, per-user limits,
  explicit downloads, radio and podcast relays.
