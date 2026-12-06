# 0002. Jellyfin API first, Emby best effort

- Status: Accepted
- Date: 2026-12-06

## Context
Existing Jellyfin and Emby apps should work against Skein on day one, while Skein's own clients need richer features.

## Decision
Implement the Jellyfin API for compatibility. Skein's native API (`api/openapi/skein.yaml`) is the contract for our own clients. Emby is best effort. Subsonic is supported for music.

## Consequences
Third-party clients work. Native features (Mixes, Wrapped, watch-together) exist only in Skein clients, so the parity matrix tracks them.
