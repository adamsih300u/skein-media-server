# Skein for Roku

Plays your movies and shows on a Roku. You load it yourself with developer mode.

## Turn on developer mode
1. On the Roku remote, press **Home** three times, **Up** twice, then **Right, Left, Right, Left, Right**.
2. Turn on the installer, accept the agreement and set a password. The Roku restarts.

## Install
1. Add these lines to `.env`:
   - `ROKU_HOST`: the Roku's IP address
   - `ROKU_DEV_PASSWORD`: the password you set
   - `ROKU_SKEIN_URL`: your server address (optional; fills in the first screen)
2. Run `make roku`.

## Sign in
1. Open the address the TV shows.
2. Sign in and type the code.

## While a video plays
| To | Press |
|----|-------|
| Turn captions on or off, or pick a track | **\*** |
| Pause or play | **Play/Pause** |
| Skip back or forward | **Left** / **Right**, or **Rewind** / **Fast forward** |
| Replay the last few seconds | **Instant replay** |
| Stop | **Back** |

## Develop
| Task | Command (in `roku/`) |
|------|----------------------|
| Check types | `npm run check` |
| Regenerate API types and colors | `npm run gen` |
| Build the package | `npm run build` |
| Read the debug console | `npm run logs` |
