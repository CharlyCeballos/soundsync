# Soundsync privacy policy

Version 2026-12-23. Soundsync asks you to accept this policy again whenever this version changes.

Soundsync is a free, open source program that runs on your own computer, as a desktop app or a command-line tool, and copies your Spotify playlists to YouTube. There is no Soundsync server and no Soundsync account. The author never receives your data. The [terms of use](TERMS.md) are a separate document, accepted together with this one.

## YouTube API Services

Soundsync uses the **YouTube API Services**. By using Soundsync you agree to be bound by the [YouTube Terms of Service](https://www.youtube.com/t/terms). Google's handling of your data is described in the [Google Privacy Policy](https://policies.google.com/privacy).

## What Soundsync reads

| From | What | Why |
|---|---|---|
| Spotify | Your user ID and display name; the playlists in your library (name, ID, number of tracks, and the owner's ID and display name, also for playlists that belong to someone else); the tracks of the playlists you choose (name, artists, album, length, Spotify ID and ISRC, the recording's international code). Read-only access. | To know what to copy and which playlists are yours |
| YouTube | Your channel name and ID, your playlists (title, description, privacy, number of videos) and the videos in them, search results, video lengths | To find each track and avoid duplicates |

Spotify's handling of your data is described in the [Spotify Privacy Policy](https://www.spotify.com/legal/privacy-policy/).

## What Soundsync changes

Only on your YouTube channel, and only after showing you a summary and getting your confirmation (in the desktop app, when you press **Write to YouTube**; on the command line, when you answer yes or run a command with `--yes`): it creates playlists, adds a line to the description of a playlist you choose to reuse, adds videos to playlists, and removes videos that no longer match a track in the Spotify playlist. It never changes the privacy of an existing playlist. It never writes to Spotify.

## What Soundsync stores

- **Nothing from Spotify or YouTube is saved on your computer.** Login tokens live in memory only and disappear when Soundsync exits. Matches found during a session are also kept in memory only.
- One small file records that you accepted this policy, and which version: `%APPDATA%\soundsync\privacy-accepted` on Windows, `~/.config/soundsync/privacy-accepted` on Linux. It holds no personal data.
- Another small file, `youtube-quota` in that same folder, counts how much of today's YouTube quota Soundsync has used, so that the next time you open it, it starts from what is left. It holds the date and two numbers, quota units and searches; nothing about your accounts, playlists or songs. The count starts over every day.
- Reports are written to disk only when you ask for one, to the file you name.
- Your `.env` file with your own Spotify and Google client IDs, and Google's client secret, may live in that same folder. You write it by hand, or the desktop app writes it with the values you type in its setup screen or import from the file Google Cloud gives you, and only when you press the button. Only your user can read the file the app writes. When you log in, the Spotify ID goes only to Spotify and the Google ones only to Google, to identify your own apps.
- The desktop app also keeps its window's web data: the app's own page and the language you picked. On Windows it is in that same folder, under `webview`; on Linux it is in `~/.local/share/soundsync-gui` and `~/.cache/soundsync-gui`. It holds nothing from Spotify or YouTube.
- Soundsync sets no cookies and lets no one else set any. The login pages open in your own browser, where Spotify and Google use their own cookies under their own policies; you manage those in your browser's settings.

Soundsync identifies the YouTube playlists it manages by a line it writes in their description (`soundsync:spotify:<playlist ID>`). That line lives on YouTube, under your control: deleting it makes Soundsync forget the link.

## What Soundsync shares

Soundsync talks only to Spotify (accounts.spotify.com, api.spotify.com) and Google (accounts.google.com, oauth2.googleapis.com, www.googleapis.com), and only to do what you ask. When you open the desktop app or `soundsync shell`, a released build also asks GitHub (api.github.com) for the latest version number so it can tell you about updates; GitHub sees your IP address and your Soundsync version, nothing else about you. Links you click in the desktop app open in your own browser. There is no analytics, telemetry or advertising.

## Revoking access and deleting data

- Soundsync revokes its Google access every time it exits, and when you press **Disconnect** next to YouTube in the desktop app.
- You can revoke Google access at any time at [myaccount.google.com/permissions](https://myaccount.google.com/permissions), and Spotify access at [spotify.com/account/apps](https://www.spotify.com/account/apps/).
- To delete everything Soundsync keeps on your computer (the `privacy-accepted` and `youtube-quota` files, your `.env` and the desktop app's web data), delete `%APPDATA%\soundsync` on Windows, or `~/.config/soundsync`, `~/.local/share/soundsync-gui` and `~/.cache/soundsync-gui` on Linux. Uninstalling the app leaves them in place. Reports stay where you saved them.

## Contact

Questions or concerns: open an issue at [github.com/CharlyCeballos/soundsync/issues](https://github.com/CharlyCeballos/soundsync/issues).
