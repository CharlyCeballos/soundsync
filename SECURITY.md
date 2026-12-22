# Security

Soundsync handles your Spotify and Google logins, so please report a vulnerability in private, not in a public issue.

## How to report

Use [**Report a vulnerability**](https://github.com/CharlyCeballos/soundsync/security/advisories/new) in this repository's Security tab. If GitHub does not offer it to you, open an issue that only asks for a private contact, with no details of the problem.

Say what an attacker could do, the version (`soundsync version`, or the bottom of the desktop app's window) and the steps to reproduce it. Never include a client secret, a token, your `.env` or a report with your playlists: made-up values are enough.

One person maintains this project in their free time. Expect a first answer within a week or so; you will be told when it is fixed, and credited if you want.

## Versions

Only the [latest release](https://github.com/CharlyCeballos/soundsync/releases/latest) gets fixes. Soundsync tells you when there is a newer one.

## What matters most here

- Login tokens leaving the computer's memory, or a grant left alive after closing the app.
- The client secret, or anything else of your `.env`, shown, logged or sent anywhere but its own platform.
- Another page or program finishing or hijacking a login through the local callback address.
- Text from Spotify or YouTube (playlist, song and channel names) running as code, in the app, in a terminal or in a spreadsheet that opens a report.
- The release files: how they are built, signed and checked.

A Desktop client's secret is not confidential by [Google's own design](https://developers.google.com/identity/protocols/oauth2#installed), and Soundsync keeps it in a plain file that only your user can read. That alone is not a vulnerability.
