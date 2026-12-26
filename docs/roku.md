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

## Connect to your server
The first screen asks for your server address. It checks the address before it goes on.

1. Choose the address row and type the address you use in a browser.
2. Choose **Connect**.

Press `*` on the sign-in screen to change the server later.

## Sign in
1. Open the address the TV shows.
2. Sign in and type the code.

## On the home screen
Press **Up** from the top row to reach the magnifying glass beside the title, then **OK** to search. Press **\*** to open your favorites, switch account or sign out.

In Movies, TV shows or a collection, press **Left** from the first column to reach the letters. Press **Left** again to open the Genre panel. When no letters show, one press opens it. Pick a line to narrow the list, or **All** to see everything. Press **Back** or **Right** to close the panel.

Mixes, Playlists and Radio sit inside a music library. Open the library, then press **Up** from the top row to reach them beside the title.

## Add and switch accounts
Anyone using this Roku can switch to any account on it, with no PIN. Don't add an account without a language filter or viewing limits to a Roku that a child uses.

1. Press **\*** and choose **Switch user**.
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
**OK**, **Up** or **Down** shows the control bar: a scrub bar over a row of icons. The row holds Pause or Play, Captions, Audio track, Language filter, Chapters, Next episode and Start over. An icon shows only when it applies to the title. The bar heads with the show poster and name, then the season, episode and title. A film shows its poster, name and year. The bar hides after six seconds of playing.

| To | Press |
|----|-------|
| Show the control bar | **OK**, **Up** or **Down** |
| Scrub | **Left** / **Right** on the bar. A held key steps further. The jump happens when you stop pressing. |
| Pause or play | **OK** on the bar, or **Play/Pause** |
| Move to the icons | **Down** |
| Move along the icons | **Left** / **Right** |
| Use an icon | **OK** |
| Back to the scrub bar | **Up** |
| Skip back or forward with the bar hidden | **Left** / **Right**, or **Rewind** / **Fast forward** |
| Hide the bar, or stop | **Back** |

**Skip intro** shows bottom right while the intro plays. **Next episode** shows there once the credits start. Press **OK** to use the button. A title with no analysed intro or credits shows none.

If the stream stops with more than 30 seconds left, the player starts it again at the same place. If it stops there again, a message shows the time and your place is saved. Press **Back**, then choose **Resume**.

## While audio plays
Music keeps playing while you browse. Open **Now playing** on the home screen to return to it.

| To | Press |
|----|-------|
| Pause or play | **OK** or **Play/Pause** |
| Previous or next track, or chapter | **Left** / **Right** |
| Skip 30 seconds | **Rewind** / **Fast forward** |
| Open the queue, shuffle, repeat, bookmarks and the sleep timer | **\*** |

## Publish as a beta app
A beta app lets up to 20 people install Skein with an access code. They need no developer mode. Roku deletes a beta app 120 days after you create it (ADR 0066).

You need a Roku developer account and one Roku in developer mode that is linked to it.

### Make the signing key (once)
1. In a terminal, run `telnet <Roku IP address> 8080`.
2. Run `genkey`.
3. Write down the password and the Dev ID.

A second `genkey` replaces the key. Every package you share must come from the same key.

### Make a package
1. Run `make roku-release`.
2. Open `http://<Roku IP address>` and choose **Packager**.
3. Check that the Dev ID matches the one you wrote down.
4. Enter an app name and a version, and the password. Choose **Package**.
5. Download the `.pkg` file.
6. Store the `.pkg` and the password outside this repository. They are the backup of the key.

Raise the version for each upload. Tag the release `roku/vX.Y.Z` before you build (ADR 0062).

### Create the beta app (once per 120 days)
1. Sign in to the Roku Developer Dashboard and choose **Beta apps** > **Create app**.
2. Enter a name and choose a country.
3. Open **Package and testing** and upload the `.pkg`.
4. Copy the access code from **Preview and Publish**.
5. Send the access code to your testers.

### Update the beta app
1. Make a new package with the same key and a higher version.
2. Upload it to the same beta app. Testers get it without a new code.

### Install as a tester
1. Open the link that Roku gives you for the access code, and sign in to your Roku account.
2. Add the app.
3. Open it and type your server address on the first screen.

### Replace the beta app
1. Create a new beta app and upload the latest `.pkg`.
2. Send the new access code to your testers.

Testers of the old app lose access when it expires.

## Develop
| Task | Command (in `roku/`) |
|------|----------------------|
| Check types | `npm run check` |
| Regenerate API types and colors | `npm run gen` |
| Build the package | `npm run build` |
| Build for sharing, with no default server | `npm run build:release` |
| Read the debug console | `npm run logs` |
