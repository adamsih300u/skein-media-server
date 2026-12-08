# Videos libraries

A Videos library shows files with little metadata as their folders are on disk.

## Add one

1. Open **Admin > Libraries**.
2. Under **Add a library**, set **Type** to `Videos`.
3. Enter the folder, for example `/mnt/media/Webshows/Christmas`.
4. Select **Add and scan**.

## Save edits to .nfo files

Skein can write only to a folder mounted read-write. With the NFS setup, add to
`.env` and run `docker compose up -d`:

    COMPOSE_FILE=compose.yaml:compose.nfs.yaml:compose.videos.yaml
    SKEIN_NFS_VIDEOS_FOLDER=Webshows

## Edit

- One video: open it and select **Edit details**.
- A whole folder: open it and select **Folder tags**.
