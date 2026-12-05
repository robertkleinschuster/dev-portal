# dev-portal

A small development portal for self-built iOS and iPadOS apps: it runs on a Mac in a
[Tailscale](https://tailscale.com) tailnet and offers every published app to the owner's iPhones and
iPads - install and update over the air (`itms-services`), development-signed, no TestFlight, no
App Store. The apps can ask it whether an update is there ([docs/api.md](docs/api.md)).

It was built for a Mac that stays on OS X 10.9, so it is one static Go binary with no dependencies
beyond Go's standard library and the `tailscale` CLI.

## What it does

- **Catalog** (`https://<mac>:8443/`, German): every app with icon, version and build, release notes
  and "Installieren"; an app's page with the previous build for going back; the devices in the
  development profile (which builds already include which device) and when the profile expires; how
  to add a new device.
- **Publish** from the command line: `devportal publish App.ipa --notes "…"` reads bundle id, name,
  version, build and icon from the package, checks its embedded profile, stores it and keeps the
  previous build for `devportal rollback <bundle-id>`.
- **API** for the apps' update checks - a fixed contract, see [docs/api.md](docs/api.md).
- **Devices and profiles** through the App Store Connect API: `devportal devices` lists the account's
  devices, `devportal devices add <UDID> <name>` registers one and recreates the managed development
  profiles with it, `devportal profile create <bundle-id> …` registers an App ID and makes its
  profile. A new device can announce its UDID itself (enrollment, below).

## Access: the tailnet is the boundary

- The server listens only on the Mac's tailnet addresses and on loopback (never on the local
  network), with the Mac's tailnet HTTPS certificate (`tailscale cert`, renewed two weeks before it
  ends). Plain HTTP on the port is redirected to HTTPS.
- It admits only the **owner's own devices** by their Tailscale identity: untagged and not shared in
  from another tailnet (`tailscale status --json`). The owner is `owner` in `config.json`, or the
  tailnet's only person when the portal first sees the tailnet (kept in the data folder).
- No accounts, no tokens. The portal never changes Tailscale's state; it only reads `status` and
  fetches its certificate.

## New device

1. On the device (logged in to Tailscale as the owner), open the portal in Safari and tap
   "Gerät anmelden": a configuration profile of Apple's *Profile Service* kind makes the device send
   its UDID, model and iOS version to the portal; nothing stays installed.
2. The catalog then shows the command for the Mac: `devportal devices add <UDID> "<name>"` registers
   the device with Apple and recreates the managed profiles.
3. Rebuild and publish the apps: only builds signed with the new profile run on the new device.
4. Install; the first time, turn on Developer Mode (Einstellungen → Datenschutz & Sicherheit →
   Entwicklermodus).

## Setup

```sh
tools/build                 # build/devportal (go-1.27 from MacPorts; no cgo)
tools/build test            # unit tests
tools/service install       # LaunchDaemon de.devportal: starts at boot, restarted when it ends
tools/service restart       # after a rebuild
```

The daemon runs as the installing user (port 8443 needs no privileges); only placing its plist in
`/Library/LaunchDaemons` asks for the admin password. Log: `~/Library/Logs/DevPortal/portal.log`.

Local files - none of them belong in a repository:

| File | What |
|---|---|
| `~/.config/dev-portal/config.json` | optional: `port` (8443), `dataDir`, `owner`, `ascKey` (App Store Connect API key: `issuer_id`, `key_id`, `private_key`), `signingCert` (PEM with the Apple Development certificate the builds sign with), `tailscale` (CLI path) |
| `~/.config/dev-portal/portal.json` | written by the portal: `{"url": "https://<name>:8443/"}` for the apps' builds |
| `~/.config/dev-portal/devices.json` | the account's devices, written by `devportal devices` |
| `~/.config/dev-portal/profiles.json` | the profiles `devportal` manages: `[{"bundle", "name", "file"}]` |
| `~/Library/Application Support/DevPortal/` | `apps/<bundle-id>/` (current and previous build), `tls/`, `owner.json`, `enrolled.json` |

## For an app

- Its build reads `portal.json` and sets `DevPortalURL` in `Info.plist` (docs/api.md), signs with a
  development profile that names the devices (`devportal profile create`), and ends with
  `devportal publish <the .ipa>`.
- Its update check: `GET <DevPortalURL>api/apps/<bundle-id>` at launch and when it comes to the front;
  when `build` differs, offer `install`. No portal reachable means no update - silently.

## Layout

`cmd/devportal` the command; `internal/`: `server` (HTTPS, routes, pages, enrollment), `access`
(identity decisions), `tailnet` (the CLI), `store` (published builds), `ipa`, `profile` (CMS
envelope), `plist` (binary and XML), `asc` (App Store Connect API), `devices`, `config`, `web`
(templates and style).

## License

MIT
