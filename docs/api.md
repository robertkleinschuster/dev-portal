# Portal API (contract)

This is a **fixed contract**: the apps' in-app update checks are built against it. Change it only
additively (new fields, new routes); never rename, remove or retype what is here.

## How an app finds the portal

At build time, each app's local build reads `~/.config/dev-portal/portal.json`:

```json
{"url": "https://apps.<tailnet>.ts.net/"}
```

and writes the value into the app's `Info.plist` as **`DevPortalURL`** (a string, always ending in
`/`). The portal writes `portal.json` itself: its own Tailscale node's full MagicDNS name (README "The
portal's node"). Builds made before the node carry the old `https://<the Mac's full MagicDNS name>:8443/`;
the contract is the same at both, see "Two addresses" below. The file is local - never
commit it, nor the URL (the repos are public). An app built without it has no `DevPortalURL` and
simply doesn't check for updates.

`<base>` below is that URL.

## `GET <base>api/apps/<bundle-id>`

The newest published build of the app.

| Status | Body | Meaning |
|---|---|---|
| 200 | see below | published |
| 404 | `{"code":"not_published"}` | nothing published for this bundle id |
| 403 | `{"code":"not_allowed","message":"<German text>"}` | this device may not use the portal (show `message`, or stay silent) |
| 503 | `{"code":"not_ready"}` | the portal doesn't know yet who the device is (Tailscale not answered yet) - ask again later; **not** a refusal |

200, `Content-Type: application/json`:

```json
{
  "bundle": "tools.robs.xournalstudio",
  "name": "Xournal Studio",
  "version": "0.1",
  "build": "12",
  "notes": "Neu: …",
  "install": "itms-services://?action=download-manifest&url=https%3A%2F%2F…%2Fapps%2Ftools.robs.xournalstudio%2Fmanifest.plist",
  "page": "https://apps.…/apps/tools.robs.xournalstudio"
}
```

- `version` = `CFBundleShortVersionString`, `build` = `CFBundleVersion` (digits and dots) of the
  published package. An update is available when `build` differs from the running app's
  `CFBundleVersion` - compare them as dot-separated numbers; a lower published build means the owner
  rolled back, which is also offered.
- `notes` is a string or `null` (release notes, German, may contain line breaks).
- `install` opens iOS's installer (`UIApplication openURL:`); iOS asks for confirmation and the app
  is replaced in place (its data stays). `page` is the app's page in the catalog.
- Answers carry `Cache-Control: no-store`.

## `GET <base>apps/<bundle-id>/install`

`302 Found` with `Location:` the app's `install` link (the same itms-services link as above, current build),
`Cache-Control: no-store`; `404` when nothing is published; the same access rules as every route (403/503 as
HTML pages). **Apps start an update by opening this URL** (`openURL:` with the https URL, so Safari comes to
the front and follows the redirect), not the itms-services link itself: iOS leaves an install that an app
starts itself "pending" while that app stays in front; from Safari it installs at once.

## Files

- `<base>apps/<bundle-id>/manifest.plist` - the install manifest of the current build.
- `<base>apps/<bundle-id>/<build>.ipa` - the package (the build is in the name, so a URL never names
  different contents; only the current and the previous build exist). Answers `HEAD` with `200` and
  `Content-Length` (iOS's installer asks for the size first and hangs without it).
- `<base>apps/<bundle-id>/<build>.png` - its icon, when the package has one.
- `<base>apps/<bundle-id>/builds/<build>/manifest.plist` - the previous build's manifest (rollback on
  the device).

## More (not used by the apps' update checks)

- `GET <base>api/apps` - `{"apps": [<the 200 object above>, …]}`, every published app by name.
- `GET <base>` - the catalog page; `GET <base>apps/<bundle-id>` - an app's page.
- `GET <base>enroll.mobileconfig`, `POST <base>enroll` - device enrollment (README "New device").

## Access

Every route, pages included: only over the tailnet (and loopback on the Mac), and only for the owner's
own devices - untagged, not shared in from another tailnet - by their Tailscale identity (the portal's
node asks Tailscale who is behind each connection; the same model as Sofa). A device Tailscale can't
place yet gets 503 `not_ready`. Plain HTTP (port 80) is redirected to HTTPS.

## Two addresses (during the move)

At the old address `https://<the Mac's name>:8443/` every route keeps answering as above; the portal's
identity check there uses the Mac's own Tailscale (`tailscale status --json`, refreshed at most every
10 s for an address it doesn't know). Once a device has reached the portal through its node:

- the links in answers at the old address (`install`, `page`, manifests) name the node;
- `GET <old>` and `GET <old>apps/<bundle-id>` (pages for people) answer `308` to the same path at the
  node; the API, `install`, manifests, packages and enrollment do **not** redirect, so an update check
  never depends on a client following a redirect.

The old address goes away once no installed build names it any more (README "Moving from the old
address").
