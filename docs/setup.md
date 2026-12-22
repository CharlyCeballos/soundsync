# Soundsync — credential setup

Each user brings their own Spotify app and Google OAuth client (see `compliance.md`: Spotify Terms VI.1.2, YouTube Policies III.D.1).
Done once per user. Author's setup completed 2026-10-26.

## Before you start

- Spotify **Premium** on the account that owns the Spotify app (required by Spotify's Personal tier).
- Use your normal browser. Google blocks sign-in in automated browsers (Playwright: “This browser or app may not be secure”).
- Create your `.env` from `.env.example` (it ships in the Windows zip, in `/usr/share/doc/soundsync/env.example` with the Debian package, and in the repo). Soundsync reads `.env` from the current folder first, then from `%APPDATA%\soundsync\.env` on Windows or `~/.config/soundsync/.env` on Linux; `--env-file` points to any other file. The desktop app reads only the config-folder file, and its first screen writes it for you: paste the IDs there, or import the file Google gives you. Keep it readable only by you (`chmod 600` on Linux). The steps below fill it in.

## 1. Spotify app

1. https://developer.spotify.com/dashboard → **Create app**.
2. Fill in:
   - App name: `Soundsync` (must not contain “Spotify” or start with “Spot”).
   - Description: personal, non-commercial use.
   - Redirect URI: `http://127.0.0.1:8888/callback` → **Add**.
   - APIs: **Web API** only.
3. Accept Developer Terms + Design Guidelines → **Save**.
4. Copy the **Client ID** to the desktop app's first screen, or to `.env` → `SPOTIFY_CLIENT_ID`. Do not copy the client secret (PKCE).
5. Other users of the same app: **User Management** (max 5).

## 2. Google Cloud project + YouTube Data API

1. https://console.cloud.google.com/projectcreate → name `soundsync` → **Create**. Check it is selected.
2. https://console.cloud.google.com/apis/library/youtube.googleapis.com → **Enable**.

## 3. Consent screen + OAuth client

1. https://console.cloud.google.com/auth/overview → **Get started**: app name `Soundsync`, support email, audience **External**, contact email, accept the User Data Policy.
2. **Audience** → **Test users** → add your Gmail. Publishing status stays **Testing**.
3. **Data Access** → **Add or remove scopes** → add `https://www.googleapis.com/auth/youtube.force-ssl` → tick its checkbox → **Update** → **Save** at the bottom of the page. Without **Save** nothing is stored; check it is listed under *sensitive scopes*.
4. **Clients** → **Create client** → type **Desktop app**, name `soundsync-cli` → **Create**.
5. The secret is shown only once, so do this right away. Desktop app: **Download JSON** and choose that file with **Import the JSON file**; it is not needed afterwards. By hand: copy **Client ID** and **Client secret** to `.env` → `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`.

## 4. Check

| Where | Expected |
|---|---|
| Spotify dashboard → app | Personal tier (Development mode until December 2026), Web API, redirect `http://127.0.0.1:8888/callback` |
| `/apis/api/youtube.googleapis.com` | Status: Enabled |
| `/auth/audience` | Testing, External, your Gmail as test user |
| `/auth/scopes` | Only `youtube.force-ssl`, under sensitive |
| `/auth/clients` | Desktop client; ID prefix matches `.env` |

Then run `soundsync config check` (or open the desktop app): it says which `.env` it read and whether every value is set, without printing them.

Final proof is the first login. Typical Google errors:

| Error | Cause |
|---|---|
| `access_denied` | Account is not a test user |
| `invalid_client` | Wrong client type or ID |
| `accessNotConfigured` (403) | YouTube Data API not enabled |

Spotify returns 403 when the user is not on the app allowlist or the owner's Premium lapsed.
