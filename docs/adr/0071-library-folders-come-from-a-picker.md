# 0071. Library folders come from a server-side picker

- Status: Accepted
- Date: 2026-12-12

## Context
Admins typed library folders as free text. A typo or a path the server cannot see (a host path instead of the container path) created a library that scanned nothing.

## Decision
- `GET /server/browse` lists the folders inside a folder on the server. It is admin only and lists folders, never files. It skips hidden folders.
- `POST /libraries` rejects any path that is not an absolute, readable folder. This holds for every client, not only the web picker.
- Clients pick a folder from the listing. No client offers a text box for a library path.

## Consequences
- An admin sees the disk as the server sees it, so container mounts are correct by construction.
- Folder names on the whole server disk are visible to admins. Files and contents are not.
- Each client needs its own picker screen. Web ships first; the parity matrix tracks the rest.
