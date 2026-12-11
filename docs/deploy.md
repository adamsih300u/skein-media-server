# Deploy Skein

Skein ships as one server plus optional workers. Pick the layout that fits your hardware.

## Images

All images come from `ghcr.io/adamsih300u/skein-media-server`.

| Tag | CPU | Contents | Use for |
| --- | --- | --- | --- |
| `latest` | AMD64, ARM64 | Server, FFmpeg | The server. Transcode workers on any board. |
| `rockchip` | ARM64 | Server, FFmpeg with RK3588 hardware encoding | Transcode workers on RK3588 boards. |
| `speech` | AMD64 | `latest` plus the speech engine | Workers that transcode and analyse speech. |

Pin a `sha-<commit>`, `rockchip-sha-<commit>` or `speech-sha-<commit>` tag to stay on one build.

## Pick a layout

| Layout | Transcodes on | Language analysis on | You deploy |
| --- | --- | --- | --- |
| Server only | Server | Not available | `latest` |
| Server with the speech engine | Server | Server | `latest`, the `language-filter` Compose profile and `SKEIN_SPEECH_URL` |
| Server and transcode workers | Workers, then server | Not available | `latest`, then `rockchip` or `latest` workers |
| Server and speech workers | Workers, then server | Speech workers | `latest`, then `speech` workers |

You can combine the last two. Transcode workers without speech add capacity. Speech workers do both jobs.

## Server

1. Copy `compose.yaml` and `.env.example` to your host.
2. Set the media folders in `.env`.
3. Run `docker compose up -d`.
4. Open port `8096` and create the first account.

## Move scans off the web server

The scanner runs the library walk, ffprobe, tag writing and scan schedules. In its own container, a scan cannot slow playback or the web UI.

Steps:

1. Add `compose.split.yaml` to `COMPOSE_FILE` in `.env`.
2. With NFS mounts, add `compose.split-nfs.yaml` after it.
3. Run `docker compose up -d`.

Settings:

- `SKEIN_SCANNER_CPUS`: the CPU cap for the scanner container. Default `2`.
- `SKEIN_SCAN_WORKERS`: concurrent ffprobe runs. Default `4`.

Language analysis runs on the web server container, because speech workers dial it.

## Scanner node

The scanner is a role of the same image. It runs in one of three places.

| Placement | You set | Database access |
| --- | --- | --- |
| Inside the server | Nothing. This is the default. | Yes |
| Own container on the server host | `compose.split.yaml` (above) | Yes |
| Remote node | `SKEIN_API_URL`, `SKEIN_API_KEY` and `--target=scanner` | None. The node works through the API. |

A remote scanner walks folders, parses names, runs ffprobe and extracts cover art. It sends the results to the server in batches. The server writes them to Postgres. Postgres needs no exposed port.

Steps:

1. Open **Admin > API keys**. Under **Worker keys**, create a key. One worker key serves every remote role.
2. Start the `latest` image on the node with `--api-url`, `--api-key` and `--target=scanner`. Add `transcode` to the target list (`--target=transcode,scanner`) to run both roles on one node.
3. Mount the media folders. Match the paths in the next section.
4. Open **Admin > Libraries** and scan a library. Check that the scan finishes.

Details:

- A scan whose node stops reporting returns to the queue.
- The node needs no `/config` volume.
- A node with no `scanner` in its target never scans. `all` does not count.

## Media folders on the server node

The server node mounts every media folder. The scanner node and the workers mount the same folders.

Requirements:

- **Same paths.** Mount each folder at the same path on every node. The scanner stores the path it sees. The server and the workers open that path.
- **Read access.** The server reads files for direct play, remux, cover art and transcodes that no worker takes.
- **Read-write access.** The server writes tags to music files and NFO files in Videos libraries. Mount those folders read-write on the server node. A read-only mount makes tag edits fail with a permission error.
- **Read-only elsewhere.** Scanner nodes and workers never write media. Mount their folders read-only.

Settings for NFS:

- `SKEIN_NFS_MUSIC_MODE`: `rw` lets the server write music tags. Default `ro`.

The server node also keeps `/config` for artwork, `/cache` for resized pictures and `/derived` for scrub-preview sheets (ADR 0059). Scanner nodes and workers need none of them.

## Back up and restore

The server makes one archive each night at 3 AM and on request. An archive holds the database, `/config` and a checksum of each file. It also holds the key secret, so keep archives as private as the database.

Settings:

- `SKEIN_BACKUP_DIR`: where archives live. Default `/backups`. Use a different disk from Postgres.
- Backups to keep: Admin > Server. Default 7. The server also keeps the last three safety backups made before a restore.

Backup and restore need `pg_dump` and `pg_restore`, version 18 or newer. The image has them. The Postgres volume mounts at `/var/lib/postgresql`. Media, `/cache` and `/derived` are not in an archive. Workers rebuild scrub previews after a restore.

Restore on a running server:

1. Open Admin > Server. Find the archive. To restore an archive from another server, choose Upload a backup first.
2. Choose Restore and type the archive name.
3. Wait. The server makes a safety backup, restarts and restores before it opens the database. The page reloads when the server is back.

The container must restart on exit. `restart: unless-stopped` in the compose files does this, and so does a Kubernetes pod. A server that cannot restart itself stays down after you choose Restore.

Restore on a new host with empty volumes:

1. Start Postgres and mount empty `/config` and `/backups` volumes.
2. Run `skein restore /path/to/skein-archive.tar.zst`. The command checks the archive and copies it into `/backups`.
3. Start the server.

A restore refuses an archive from a newer server. Update the server first.

Behind a reverse proxy, raise the request body limit for `POST /api/v1/backups/upload` to the size of your archives.

## Upgrade Postgres to a new major

A new Postgres major cannot open the old data folder. You move the data by backup and restore. The upgrade stops the server for a few minutes. It replaces the database, so you make a backup first.

1. Open Admin > Server and choose Back up now. Download the archive.
2. Stop the stack.
3. Move the old Postgres volume aside. Keep it until the check in step 7 passes.
4. Set the new image tag in the compose file. Raise `PG_MAJOR` when the new major is above the image's client.
5. Start Postgres on an empty volume.
6. Run `skein restore` on the archive, then start the server.
7. Open Admin > Server. Check that it shows "Database upgraded from N to M" and no backup warning.

## Add transcode workers

A worker dials the server. It opens no port, no database and keeps no files.

Settings:

- `SKEIN_API_URL`: the address of the server.
- `SKEIN_API_KEY`: a worker key.

Steps:

1. Open **Admin > API keys**. Under **Worker keys**, enter a name and select **Create key**.
2. Store the key as a secret in your cluster.
3. Apply `deploy/k8s/skein-worker.yaml` for RK3588 nodes, or `deploy/k8s/skein-worker-amd64.yaml` for an AMD64 node.
4. Mount your media at the same paths the server uses.

The worker appears in **Admin > Workers** with its CPU and hardware encoders. A node name sets the worker ID, so a restart keeps the worker's settings.

## Add speech to a worker

Use the `speech` image with the AMD64 worker manifest. The image starts the speech engine beside the worker.

1. Apply `deploy/k8s/skein-worker-amd64.yaml`. It uses the `speech` tag.
2. Open **Admin > Workers**.
3. Check that the worker shows the **Speech** badge.

Details:

- The badge shows while the engine answers. The server sends language analysis only to workers that show it.
- The engine sizes its threads from the CPUs the pod may use. Set `SPEECH_THREADS` to override the count.
- The model downloads when the pod starts. Allow about 1.5 GB of space and a few minutes.
- Speech stops when a video starts on the same worker. It resumes from the last saved word.
- Only AMD64 runs the speech engine.

## Run speech on the server

Use this layout when you have no speech worker. Language analysis runs on the server.

1. In `.env`, set `COMPOSE_PROFILES=language-filter` and `SKEIN_SPEECH_URL=http://speech:8000`.
2. Run `docker compose up -d`.
3. Open **Admin > Language filter** and mark titles to analyse.

Without `SKEIN_SPEECH_URL`, the server has no engine and titles wait for a speech worker. With it, the server uses its own engine only while no speech worker is connected. Analysis on the server slows playback on a shared host. Set `SPEECH_THREADS` in `.env` to cap it. The default is 4.

## Where each job runs

| Job | First choice | Then | Last |
| --- | --- | --- | --- |
| Transcode | Least busy worker | Other workers | Server |
| Language analysis | AMD64 speech worker | Other speech workers | Server engine |

**Admin > Language filter** shows the node that runs each title.

## Check your layout

1. Open **Admin > Workers**. Each worker shows its CPU, encoders and Speech badge.
2. Start a transcode. The worker's card shows it under converting.
3. Start an analysis in **Admin > Language filter**. The job shows its node.
