# Contributing

Bug reports, translation fixes and pull requests are welcome, in English or Spanish. For anything larger than a fix, open an issue first: the platforms' rules leave little room, and it is a pity to write code that cannot go in.

Report a vulnerability in private: [SECURITY.md](SECURITY.md). Everyone here follows the [code of conduct](CODE_OF_CONDUCT.md).

## Before you start

Read [docs/compliance.md](docs/compliance.md). Spotify's and YouTube's terms decide much of how Soundsync works, and some reasonable ideas are ruled out by them:

- Each user brings their own Spotify app and Google client. No shared credentials, no server in between.
- Only the OAuth scopes listed in the [README](README.md#oauth-scopes).
- Tokens and what the APIs answer stay in memory. Nothing of it is written to disk, except the report the user asks for.
- Nothing is written to YouTube before the user has seen it and confirmed.
- Spotify's and YouTube's logos never share a view.

**Never put real data in the repository, an issue or an AI tool:** no `.env`, tokens, API answers, reports or logs with someone's playlists. Song IDs and ISRCs in tests are made up.

## Build and test

You need Go 1.26. The tests use fake Spotify and YouTube servers, so they need no accounts and no network:

```bash
go vet ./...
go test ./...
go run ./cmd/soundsync shell
```

To run it against the real services, set up your own credentials with [docs/setup.md](docs/setup.md). The desktop app has its own tools and tasks: [gui/README.md](gui/README.md).

## Pull requests

- One subject per pull request, with a test that fails without the change.
- `gofmt`, and for the page `pnpm run lint`. CI runs everything on Linux and Windows.
- Code, comments and commits in English. Every text the user sees goes in both languages: `internal/i18n/es.go` for Go, `gui/frontend/src/i18n` for the page. The tests fail if one is missing.
- A new dependency needs a reason: say what it saves and what else you looked at.
- If what Soundsync reads, stores or sends changes, `PRIVACY.md` changes with it.

By contributing you agree that your work is published under the project's [MIT license](LICENSE).
