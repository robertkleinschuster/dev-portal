# dev-portal

A small development portal for self-built iOS and iPadOS apps: it runs on a Mac in a
[Tailscale](https://tailscale.com) tailnet and offers every published app to the owner's iPhones and
iPads - install and update over the air (`itms-services`), development-signed, no TestFlight, no
App Store. The apps can ask it whether an update is there ([docs/api.md](docs/api.md)).

It was built for a Mac that stays on OS X 10.9, so it is one static Go binary: Go's standard library
plus [tsnet](https://tailscale.com/kb/1244/tsnet), which makes the portal its own small Tailscale node
`apps` - so it answers at `https://apps.<tailnet>.ts.net/`, and typing `apps/` in Safari is enough.

## What it does

- **Catalog** (`https://apps.<tailnet>.ts.net/`, German): every app with icon, version and build, release notes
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

- The portal is its own Tailscale node (`apps`, a userspace node inside the portal's process, its state
  in the data folder). It serves HTTPS on 443 with the node's tailnet certificate (Let's Encrypt
  through Tailscale, kept and renewed by tsnet) and plain HTTP on 80, which only redirects to HTTPS.
  It is not on the local network at all. On the Mac itself it also answers on loopback (`port`, 8443).
- It admits only the **owner's own devices** by their Tailscale identity: for every connection the node
  asks Tailscale who is behind the remote address (WhoIs). Untagged and not shared in from another
  tailnet. The owner is `owner` in `config.json`, or the tailnet's only person when the portal first
  sees the tailnet (kept in the data folder).
- No accounts, no tokens. The Mac's own Tailscale stays as it is: the portal never changes its state.

## The portal's node

The node is **tagged** (`tag:devportal`): it belongs to no person (so it doesn't carry the owner's
identity, and its key doesn't expire), and the tailnet policy decides who reaches it. Once, in the
Tailscale admin console:

1. **Access controls** - let the tag exist and the owner's devices reach it (merge into the policy;
   when a grant from `autogroup:member` to `*` is already there, the grant below is covered by it):

   ```json
   "tagOwners": {
     "tag:devportal": ["autogroup:admin"]
   },
   "grants": [
     {"src": ["autogroup:member"], "dst": ["tag:devportal"], "ip": ["tcp:443", "tcp:80"]}
   ]
   ```

   Nothing with `tag:devportal` as its source: the node only answers, it reaches nothing in the tailnet.
   **DNS**: MagicDNS and HTTPS certificates on (the portal needs both).
2. **Settings → Keys → Generate auth key**: not reusable, not ephemeral, pre-approved, tag
   `tag:devportal`. Put it on the Mac:

   ```sh
   (umask 077; pbpaste > ~/.config/dev-portal/authkey)
   ```

   The running portal uses it within a minute and deletes the file once the node is in; the node keeps
   its own state after that. A key that is refused (policy not yet saved, other tags) is tried again
   every 5 minutes; `devportal status` shows why.

Without a key the node offers a login link instead (`devportal status`, and the log); it still asks
for `tag:devportal`, so it is only accepted for someone allowed to apply that tag. `nodeName` and
`nodeTags` in `config.json` change the name and the tags.

`devportal status` shows the node's state, name, addresses, tags and the URL in `portal.json`.

## Moving from the old address

Before the node, the portal answered at `https://<the Mac's name>:<port>/` (8443) on the Mac's own
tailnet addresses, and apps built then carry that as `DevPortalURL`. During the move the portal keeps
that address too (package `legacy`, through the host's `tailscale` CLI, read-only):

- Until a device has reached the portal through the node, everything stays as it was:
  `portal.json` and every link name the old address.
- The first owner's device that opens the node (`https://apps.<tailnet>.ts.net/`) proves that the
  policy lets the devices in. Then `portal.json` names the node (new builds bake it in), and at the old
  address the catalog and app pages redirect there (308), while the API, `install`, the manifests and
  packages and enrollment keep answering there directly - with links that name the node. So builds made
  before the move still find their updates, and the update they install is a build that names the node.
- **Dropping the old address**: once every installed app has been updated to a build that names the
  node (the log names each device still using the old address, at most hourly:
  `grep "old address" ~/Library/Logs/DevPortal/portal.log`), delete
  `internal/legacy` and the code using it in `internal/server`, and the old address is gone. Until then
  it costs one `tailscale status --json` a minute.

## New device

1. On the device (logged in to Tailscale as the owner), open `apps/` in Safari and tap
   "Gerät anmelden": a configuration profile of Apple's *Profile Service* kind makes the device send
   its UDID, model and iOS version to the portal; nothing stays installed.
2. The catalog then shows the command for the Mac: `devportal devices add <UDID> "<name>"` registers
   the device with Apple and recreates the managed profiles.
3. Rebuild and publish the apps: only builds signed with the new profile run on the new device.
4. Install; the first time, turn on Developer Mode (Einstellungen → Datenschutz & Sicherheit →
   Entwicklermodus).

## Setup

```sh
tools/build                 # build/devportal (go-1.27 >= 1.27.3 from MacPorts; no cgo)
tools/build test            # unit tests
tools/service install       # LaunchDaemon de.devportal: starts at boot, restarted when it ends
tools/service restart       # after a rebuild
```

The daemon runs as the installing user: the node's ports 443 and 80 are inside its own userspace
network stack, not the Mac's, so nothing needs root; only placing the plist in `/Library/LaunchDaemons`
asks for the admin password. Log: `~/Library/Logs/DevPortal/portal.log`.

Local files - none of them belong in a repository:

| File | What |
|---|---|
| `~/.config/dev-portal/config.json` | optional: `nodeName` (`apps`), `nodeTags` (`["tag:devportal"]`), `port` (8443: loopback and the old address), `dataDir`, `owner`, `ascKey` (App Store Connect API key: `issuer_id`, `key_id`, `private_key`), `signingCert` (PEM with the Apple Development certificate the builds sign with), `tailscale` (the host's CLI, for the old address) |
| `~/.config/dev-portal/authkey` | a Tailscale auth key for the node's first login; deleted by the portal once the node is in |
| `~/.config/dev-portal/portal.json` | written by the portal: `{"url": "https://apps.<tailnet>.ts.net/"}` for the apps' builds |
| `~/.config/dev-portal/devices.json` | the account's devices, written by `devportal devices` |
| `~/.config/dev-portal/profiles.json` | the profiles `devportal` manages: `[{"bundle", "name", "file"}]` |
| `~/Library/Application Support/DevPortal/` | `apps/<bundle-id>/` (current and previous build), `tsnet/` (the node's state and keys - never copy it to another machine), `node.json` (its status), `moved.json`, `tls/` (the Mac's certificate for the old address), `owner.json`, `enrolled.json` |

## For an app

- Its build reads `portal.json` and sets `DevPortalURL` in `Info.plist` (docs/api.md), signs with a
  development profile that names the devices (`devportal profile create`), and ends with
  `devportal publish <the .ipa>`.
- Its update check: `GET <DevPortalURL>api/apps/<bundle-id>?installed=<its CFBundleVersion>` at launch and when it
  comes to the front; when `build` differs, offer `<page>/install`. No portal reachable means no update - silently.
  `installed` lets the portal show which device runs which build (the Portal app, `GET api/apps`).
- The shared client for this is `ios/DevPortal/` here (Foundation only): copy it.

## The Portal app

`ios/` is the portal's own iOS/iPadOS app (catalog, installs and updates, which device runs which build,
the profile's devices and expiry, notifications about new builds). See [docs/ios.md](docs/ios.md);
`tools/ios publish` publishes it to the portal itself.

## Layout

`cmd/devportal` the command; `ios/` the Portal app (docs/ios.md), `tools/ios` its build; `internal/`: `installs`
(which build each device reported), `server` (listeners, routes, pages, enrollment), `node`
(the tsnet node: login, status, WhoIs, certificate), `access` (identity decisions), `legacy` (the old
address through the host's CLI, until it is dropped), `store` (published builds), `ipa`, `profile` (CMS
envelope), `plist` (binary and XML), `asc` (App Store Connect API), `devices`, `config`, `web`
(templates and style).

## License

MIT
