# Soundsync — platform rules (Spotify + YouTube)

Reviewed 2026-10-26. Spotify part re-checked 2026-12-12 against the Terms and Policy that apply from **2027-01-07** (see "Tiers and terms of 2026-12-08"). YouTube part re-checked 2026-12-16. Source for `planV2.md` (todo 1.8) and the README.
Clause numbers point at the documents below; re-check them if a version date changes.
Not legal advice.

| Document | Version reviewed |
|---|---|
| Spotify Developer Terms | v10, effective 2025-05-15 (replaced on 2027-01-07) |
| Spotify Developer Policy | effective 2025-05-15 (replaced on 2027-01-07) |
| Spotify Developer Terms | last updated 2026-12-08, binding for existing developers from 2027-01-07 (read 2026-12-12) |
| Spotify Developer Policy | effective 2027-01-07 (read 2026-12-12) |
| Spotify Design & Branding Guidelines | page as of 2026-10-26, re-checked 2026-11-02 (logo kit files dated 2024-08-19); the version linked from the 2026-12-08 Terms (`developer.spotify.com/personal/documentation/design.md`) read 2026-12-16 |
| Spotify quota modes + "February 2026 Dev Mode changes" | page as of 2026-10-26 |
| Spotify blog "Updates to Spotify for Developers", access tiers, Personal rate limits, "December 2026" Web API changes | pages as of 2026-12-12 |
| YouTube API Services Terms of Service | last updated 2026-11-06 (read 2026-12-16) |
| YouTube API Services Developer Policies | last updated 2026-11-06 (read 2026-12-16) |
| YouTube Required Minimum Functionality | last updated 2026-12-03 (read 2026-12-16); it covers players, not playlists |
| YouTube API Services Branding Guidelines | last updated 2026-12-15 (read 2026-12-16) |
| Google EU User Consent Policy | last updated 2024-07-31, according to its help page (read 2026-12-16) |
| Spotify Compliance Tips | page as of 2026-11-02 |
| Google Software Principles | page as of 2026-11-02 (part of the YouTube API ToS, §2.1) |

YouTube's revision history has one entry after 2026-06-01: the Branding Guidelines of 2026-12-15 (minimum logo heights). The ToS, Developer Policies and RMF pages show newer dates without an entry of their own. The clauses cited here were compared with the live text on 2026-12-16 and still say the same; no earlier copy was kept, so a small change elsewhere in those pages could go unnoticed.

## Verdict

Allowed. Spotify Developer Policy III.9 bans transferring data to another service **except** "for the purpose of enabling a user to transfer their personal data, or the metadata of the user's own playlists to another service" (wording from 2027-01-07; before it said "the user's playlists"). That is exactly Soundsync for the playlists the user owns. Collaborative playlists owned by someone else are an accepted risk (see below). YouTube has no rule against metadata from other services as long as it is not presented as YouTube search results.

## Spotify

### Access (Personal tier, called Dev Mode until 2026-12-08)

- Since 2026-12-08 Development Mode is the **Personal tier**: "For hobby projects, learning, and personal use". Dev Mode apps moved on their own; nothing to do in the dashboard.
- Max **5 users** per app, each added under User Management; others get 403 (since 2026-03-09). The wording disagrees: the access tiers page says "The app owner and up to five other Spotify users", the blog says "up to 5 users". Soundsync docs keep 5.
- App owner needs **active Premium**; if it lapses the app stops working.
- Quota: one bucket shared by all the apps of a developer account; limits "not published and are subject to change". A 429 without a reason is a rate limit (retry after `Retry-After`); `QUOTA_EXCEEDED` means stop, no automatic retry. The Spotify client retries the first (three tries in all, waits of up to 30 s) and never the second.
- Extended quota is now the **Business tier**: verified businesses only (Know Your Business), the 250k MAU minimum is gone. **Partner** is for large companies working with Spotify. Soundsync stays in the Personal tier for good.
- Refresh token lifetime shown in dashboard: 180 days.

### API changes that affect code (Feb 2026)

- Use `/playlists/{id}/items`, not `/tracks`. JSON: `tracks` → `items`, `tracks.items[].track` → `items.items[].item`.
- Items readable only for playlists the user **owns or collaborates on**. Followed playlists of others → skip + report. (API limit lifted in December 2026, see below; the skip stays because of Policy III.9.)
- `GET /me/playlists` still works. `external_ids` (ISRC) was removed then restored (March 2026).
- Search `limit` max 10 (not used by Soundsync, noted for reference).

### API changes (December 2026)

- `GET /playlists/{id}/items` again reads "Accessible user-owned playlists ... without ownership or collaboration". Soundsync keeps skipping followed playlists: Policy III.9 only allows the user's own playlists. The skip is decided by owner (`Playlist.AccessFor`), not by the 403, so it still holds. The messages give that policy as the reason, not the API (todo S.2).
- Back in the Personal tier: `GET /artists`, `GET /tracks` and the other "Get Several" endpoints, and fields such as `available_markets` and `label`. Not used by Soundsync.
- No change to `GET /me`, `GET /me/playlists`, scopes or `external_ids`.

### Rules

| Rule | Source | Impact |
|---|---|---|
| Private, personal, non-commercial use | Terms III.1.1, Policy III.10, IV.2 | Free app; no ads, no paid tier |
| Request only needed data | Terms V.3, Policy I.1.1 | Scopes: `playlist-read-private`, `playlist-read-collaborative` only |
| No ML training / no analysis of Spotify Content | Policy III.13–III.14 | Matching is search, no metrics derived |
| No integration with streams of another service | Policy III.5 | No playback, no previews in GUI |
| No mimicking Spotify core experience | Policy III.11 | Not a player |
| Do not store Spotify Content indefinitely; cache only if strictly needed | Terms IV.3.1.1, IV.3.2 | No local cache (`map.json` dropped) |
| Delete user data on disconnect, ≤5 days | Terms V.8, Appendix A.5(c) | Nothing stored on disk; tokens RAM only |
| Security Codes (Client ID) per app, not disclosed to third parties | Terms VI.1.2–VI.1.3 | Bring-your-own Client ID; never embedded in public binaries |
| Attribute Spotify content; link back to Spotify | Policy II.4.1–II.4.2 | Report: “Data from Spotify” + `open.spotify.com` link per track |
| App name must not start with “Spot” or include “Spotify”; no implied endorsement | Policy II.1, VI.2; Terms IX.7 | “Soundsync” OK |
| Permissions unused 90 days may be suspended | Terms IX.8.5 | Expect re-enabling after long idle |
| Transfer only the metadata of the user's **own** playlists | Policy III.9 (2027-01-07) | Owned: yes. Followed: skipped by owner. Collaborative owned by someone else: copied, accepted risk (author, 2026-12-16) |
| AI coding tools may receive only Documentation, Sample Materials and APIs, "strictly prohibited from inputting ... any other Spotify Content"; the provider must not keep it past the session, train on it or pass it on; disclose the tool and its use if Spotify asks | Terms IV.4 (new, 2026-12-08) | Never give an AI tool real API responses, `soundsync spotify` output, reports or logs with playlist data; fixtures are invented, IDs and ISRCs included (since 2026-12-16); the AI provider's data settings must rule out training; its 30-day retention is an accepted risk (see below) |
| Spotify Marks only "to promote your use, and the results of your use, of the Spotify Platform"; never in the app's name | Terms III.1.4, IV.2.3.b | Logo only as attribution next to Spotify metadata; "Soundsync" OK |
| Users must accept an end user agreement with minimum terms: no warranties for Spotify, no derivative works or reverse engineering of the Spotify Platform/Content, developer responsible, Spotify as third-party beneficiary | Terms V.11 | `TERMS.md`, accepted with the privacy policy before the first login (GUI and CLI); one version for both documents (`internal/consent`). No exception for personal use or own credentials. Whether v10 had it was not checked: no copy at hand, and it binds now either way |
| Privacy policy shown before install or sign-up: what is collected, use, sharing, contact, cookies and how to manage them | Terms V.12 | `PRIVACY.md`, linked from the README and the consent |

### Legal terms (2027-01-07)

Apply to the developer (the author, and each user with their own Spotify app), not to the code. Terms IX.10: law and courts of New York (US), New South Wales (Australia), Sweden (everyone else); class action and jury trial waivers. Section X: mandatory individual arbitration (NAM in the US, SCC Stockholm elsewhere), after a 30-day notice period; not for consumers in Australia, the UK or the EU. No opt-out clause found. Accepted by using the platform after 2027-01-07; all apps must comply by then.

### Design Guidelines (GUI, phase 4)

- Attribute with the official logo: full logo ≥70px, icon alone ≥21px (only if no room). Exclusion zone = ½ icon height. Green logo only on black/white; monochrome otherwise. Never modify it.
- Spotify metadata "must always be accompanied by the Spotify brand" and "must always link back" (#attribution, #using-spotify-metadata).
- Link back on every playlist/track; text `OPEN SPOTIFY` (or `GET SPOTIFY FREE` if not installed).
- Metadata exactly as provided; truncation OK only if the full text is reachable (tooltip). Layout fits playlist 25 / artist 18 / track 23 chars.
- "Never show more than 20 items in a content set", with a link to the Spotify app at the end (#how-to-display-provided-content).
- Cover art: untouched, no crop, no overlays, rounded 4px (small/medium) or 8px (large). Soundsync v1 shows no cover art.
- No co-branding: never show Spotify and YouTube logos together; Spotify content never seated next to content from similar services → Spotify selection view and YouTube result view are separate.
- Soundsync's own logo must not look like Spotify's (no green, no circle, no waves).

How the GUI does it (2026-11-02):

- Official 2024 full logo, black on the light theme and white on the dark one (always allowed), 28px tall (≈100px wide) with a clear space of ≥14px.
- Library: pages of 20, `OPEN SPOTIFY` on every playlist and after every page; names truncated with the full name as tooltip; followed playlists shown disabled with the reason.
- The plan's song list (Spotify view) has its own pages of 20 and `OPEN SPOTIFY` per song.
- Checked against the new page on 2026-12-16: same logo sizes, clear space, colors, 20-item limit and link texts; nothing to change. It says to "always link to the Spotify app" where one exists and is silent on link formats; Soundsync keeps `https://open.spotify.com` links, which also work without the app and satisfy Policy II.4.2.

### Compliance Tips (developer.spotify.com/compliance-tips)

- Request only needed scopes; do not store what can be fetched; deleting data should be one easy button; explain data use (#focus-on-the-user) → GUI: **Disconnect** per account, nothing stored, consent screen and privacy policy.
- Disallowed: "Synchronization: Syncing sound recordings accessed via the Spotify Platform with other recordings, lyrics, or video" (#disallowed-use-cases). Soundsync reads playlist metadata, never sound recordings → see accepted risks.

## YouTube

### Rules

| Rule | Source | Impact |
|---|---|---|
| No API credentials in open source projects; one API project per client; never share credentials | Policies III.D.1 | Bring-your-own OAuth client; `.env` gitignored |
| Published privacy policy, accepted by the user before use, always reachable | ToS §7, Policies III.A.2 | `PRIVACY.md` from v1 (todo D.4, 2.15) |
| Link YouTube ToS; own terms say users are bound by it | Policies III.A.1 | First-run notice (todo 2.15) |
| Privacy policy must say it uses YouTube API Services, link Google Privacy Policy, explain revocation (myaccount.google.com/permissions) | Policies III.A.2 | Content of `PRIVACY.md` |
| Actions on YouTube clearly initiated by the user, consent before execution, show which channel | Policies III.C.2, III.E.3.d–e, III.I.2 | Show channel + summary (create / +N / −M), confirm; `--yes` to skip (todo 2.5) |
| Do not change playlist privacy unless the user says so | Policies III.E.3.f | Privacy only set on create (`--privacy`, default private) |
| Authorized data stored ≤30 days, then delete or refresh | Policies III.E.4.c | No local cache of YouTube IDs; marker in playlist description is the identity |
| Revoke token when the user disconnects; delete data ≤7 days | Policies III.D.2, III.E.4.g | Call Google `revoke` at end of run (todo 2.14) |
| Do not alter search results or mix other sources into them | Policies III.C.5 | Picking one result is fine; never present Spotify data as YouTube results |
| Make clear YouTube is the source of YouTube content | Policies III.F.2 | Report: “Data from YouTube” + video link |
| No derived metrics from API data | Policies III.E.4.h | Match ranking stays internal |
| No scraping, no undocumented APIs | Policies III.E.6, III.D.7 | Data API only |
| Installed apps must be updatable to current API versions | Policies III.B.1 | Update notice when the app or `shell` opens (todo 3.5); no auto-update |
| Quota: default 10,000 units/day for all endpoints except search; `search.list` = 1 unit **plus** its own bucket of 100 calls/day (overview updated 2026-10-15; before it cost 100 units of the shared pool). Invalid requests cost at least 1 unit | ToS §15, Policies III.D.3, Data API overview | ~100 tracks/day, limited by searches; inserts cost 50 units each (~199/day); extension needs a compliance audit. Soundsync keeps its own count of the day in `youtube-quota` (date, units, searches), with no API data in it (III.E.4) |
| Projects idle 90 days may be curtailed | Policies III.D.4 | Expect re-enabling after long idle |
| No public statements implying YouTube endorsement | ToS §13 | README wording |

### Branding Guidelines (GUI, phase 4)

| Rule | Source | Impact |
|---|---|---|
| Use the "Developed with YouTube" logo when the app would be useless without YouTube | Branding Guidelines, "Developed with YouTube logo" | Soundsync's output is YouTube playlists → this mark, not the YouTube logo |
| Feature it on any page where the YouTube API has a presence, next to the YouTube content, never the most prominent element | "Logo Sizing and Placement" | Every YouTube view (step 2, step 3) shows it above the content, smaller than the heading |
| Minimum height for Data API apps: 20px for the YouTube logo, 12px for the icon (new, 2026-12-15) | "Logo Sizing and Placement" | The mark is 30px high, which leaves the word "YouTube" in it at 20.3px: do not make it smaller (`.yt-badge`). Our files match the official ones of 2026-12-16 |
| Logos must link to YouTube content | "Requirements" | It links to the user's channel |
| Do not change the YouTube logo's colors; the "Developed with YouTube" mark may be one solid color | "Requirements" | Official dark-text / light-text files per theme, only transparent margins trimmed |
| Never combine "YouTube"/"YT" with the app's name; no YouTube marks in names or icons | "Naming" | "Soundsync"; own icon (cobalt list + chevron, no play triangle) |
| Each page or feature that shows YouTube content must make YouTube clear as the source; with mixed sources, attribute each YouTube item | Policies III.F.2.a–b | The plan never mixes sources in one view (see accepted risks); every video row links to youtube.com |

### GUI rules from the Developer Policies

- III.A.1–A.2: links to the privacy policy, YouTube ToS, Google Privacy Policy and the revocation page are in the footer of every screen and in the consent screen.
- III.C.2, III.E.3.d–e: the plan lists each change (create, use and describe, add N, remove M) with its quota cost and the channel; nothing is written until **Write to YouTube**.
- III.D.2.c: **Disconnect** revokes Google's token at once; quitting the app revokes it too.

### EU User Consent Policy (YouTube API ToS §9.2)

It applies to users in the EEA, the UK and Switzerland. Nothing to change:

- Consent for cookies or local storage "where legally required": no cookies. The desktop app stores one value, the language the user picks, and `PRIVACY.md`, accepted before use, says so.
- Consent for ads personalization: there are no ads.
- Records of consent: the `privacy-accepted` file on the user's computer. The author has no server and receives nothing.
- Say who receives personal data, how they use it and how to revoke: `PRIVACY.md` names Google, Spotify and GitHub, links Google's and Spotify's policies and gives both revocation pages.

Review this again before adding analytics, ads or an embedded player.

### Google Software Principles (YouTube API ToS §2.1)

- Upfront disclosure → the consent screen says what Soundsync reads and writes before any login.
- Simple removal → per-user `.msi` uninstalls from Settings → Apps with nothing left in the install folder, the Start menu or the registry (tested 2026-11-02); `apt purge` removes the `.deb`. The user's own files (`.env`, consent, the day's quota count, the window's web data) stay, as user data; `PRIVACY.md` and the README name every folder. On Linux the web data is outside the settings folder, in `~/.local/share/soundsync-gui` and `~/.cache/soundsync-gui` (found 2026-12-16).
- No bundling, no self-reactivation, no silent settings changes: none apply.

### Google OAuth facts

- Consent screen in **Testing**: max 100 test users; refresh tokens expire after 7 days.
- User type **Personal** (support.google.com/cloud/answer/15549945, read 2026-12-16): only the account that created the project can log in; no test users, no unverified-app screen, no 7-day expiry. It is chosen once, for a new project, and cannot be changed. Not used: it would only save adding yourself as a test user, and `docs/setup.md` works as it is (todo P.7).
- Desktop client secret is not confidential, but it is shown **only once** at creation; the token endpoint requires it even with PKCE (todo 1.3).
- Desktop clients accept any loopback port; no redirect URI registration.

## Accepted risks

- **Collaborative playlists owned by someone else** (author, 2026-12-16). Policy III.9 allows transferring "the metadata of the user's own playlists" from 2027-01-07. Neither the Policy nor the Terms defines "own" or mentions collaborative playlists. Soundsync keeps copying them: the user is one of their editors. If Spotify says otherwise, the change is one case in `Playlist.AccessFor`.
- **AI provider retention** (author, 2026-12-16). Terms IV.4 says the provider of an AI coding tool must not keep the input past the session; Claude keeps it 30 days on standard plans (`code.claude.com/docs/en/data-usage`, read 2026-12-16), and zero retention is only for Enterprise, on request. Accepted because only public Spotify documentation and this repo's code are given to the tool: never real API responses, `soundsync spotify` output, reports or logs with playlist data. Commercial plans do not train on the input unless an admin opts in; on a personal plan the training setting must be off.
- The CSV/JSON report pairs a Spotify track with a YouTube video. That pairing is the transfer allowed by Spotify Policy III.9; keep it plain text, no logos or thumbnails, saved only when the user asks.
- “Spotify → YouTube” as a description pairs both brands. Keep it textual, never with logos. The same goes for the strip with today's quota: it is on every screen, the Spotify views included, so it names YouTube in plain text, without its mark or any of its content.
- **Match results (GUI)** (author, 2026-12-23, without asking Spotify: todo R.35). YouTube wants each video attributed when sources mix (III.F.2.b); Spotify wants its logo next to any of its metadata and never seated next to a similar service. No clause resolves showing a song beside its video. Soundsync never does: the plan has a YouTube view (videos, the "Developed with YouTube" mark, the write button) and a Spotify view (songs, the Spotify logo, `OPEN SPOTIFY`) that swap the whole region, linked only by the song's position number.
- **Compliance Tips "Synchronization".** It bans syncing *sound recordings* with other recordings or video. Soundsync never accesses recordings, only playlist metadata, which Policy III.9 allows to transfer; the pairing lives in plain text (plan and report).
