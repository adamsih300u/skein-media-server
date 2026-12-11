# Skein for Roku

Plays your videos, music, audiobooks, podcasts and Live TV on a Roku. You load it yourself with developer mode.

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

## On the home screen
Press **\*** to search, open your favorites, switch account or sign out.

## Add and switch accounts
Anyone using this Roku can switch to any account on it, with no PIN. Don't add an account without a language filter or viewing limits to a Roku that a child uses.

1. Press **\*** and choose **Switch account**.
2. Choose **Add account**.
3. On your phone or computer, sign in as that person and open **User settings** > **Sign in a TV**.
4. Enter the code from the TV.

To remove an account, switch to it, press **\*** and choose **Sign out**.

## Wrapped
Open **Wrapped** in the Libraries row. The tile shows unless you turned Wrapped off in User settings on the web.

| To | Press |
|----|-------|
| Next or previous slide | **Right** / **Left** |
| Hold or release a slide | **Play/Pause** |
| Close | **Back** |

## While a video plays
| To | Press |
|----|-------|
| Turn captions on or off, or pick a track | **\*** |
| Pause or play | **Play/Pause** |
| Skip back or forward | **Left** / **Right**, or **Rewind** / **Fast forward** |
| Replay the last few seconds | **Instant replay** |
| Pick an audio track or chapter, turn the language filter on or off for this video, start over, or play the next episode | **Up** |
| Stop | **Back** |

**Skip intro** shows bottom right while the intro plays. **Next episode** shows there once the credits start. Press **OK** to use the button. A title with no analysed intro or credits shows none.

## While audio plays
Music keeps playing while you browse. Open **Now playing** on the home screen to return to it.

| To | Press |
|----|-------|
| Pause or play | **OK** or **Play/Pause** |
| Previous or next track, or chapter | **Left** / **Right** |
| Skip 30 seconds | **Rewind** / **Fast forward** |
| Open the queue, shuffle, repeat, bookmarks and the sleep timer | **\*** |

## Develop
| Task | Command (in `roku/`) |
|------|----------------------|
| Check types | `npm run check` |
| Regenerate API types and colors | `npm run gen` |
| Build the package | `npm run build` |
| Read the debug console | `npm run logs` |
