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

## `GET <base>api/apps/<bundle-id>[?installed=<build>]`

The newest published build of the app.

**`installed`** (optional, added 2026-12): the app's own `CFBundleVersion`. The portal records that the
asking device (by its Tailscale identity) runs that build, for the catalog's "which device has which
build" (`GET <base>api/apps` below). The answer is the same with or without it; a value that is no build
is ignored. iOS lets no app see the other apps on a device, so these reports are the only source - every
app's update check should send it. Nothing is recorded for a 404, nor for the Mac itself (loopback).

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

**Open it in Safari** (2026-12): with another default browser (Firefox, Chrome), `openURL:` of the https URL
opens that browser, which doesn't hand the redirect's itms-services link to iOS's installer. Apps open
`x-safari-https://<host>[:port]<path>` (the same URL with the scheme replaced; iOS 17+ always opens Safari),
then - when that can't be opened (older iOS) - the https URL, then the `install` link. The shared client
`ios/DevPortal` (`DPRelease installURLs`, `DPOpenInOrder`) does exactly that. The portal's own pages do the
same for iOS browsers that name themselves in the user agent (`FxiOS`, `CriOS`, `EdgiOS`, `OPiOS`, `OPT`):
their "Installieren" is the `x-safari-https://` link of the install page, with a hint. No feature tells
whether a browser passes itms-services on, so the user agent is the only signal; a browser that sends
Safari's exact user agent gets the itms link.

`GET <base>apps/<bundle-id>/builds/<build>/install` (added 2026-12) does the same for the previous build
(the `previous` of `GET <base>api/apps`): a rollback on the device; `404` for any other build.

## Files

- `<base>apps/<bundle-id>/manifest.plist` - the install manifest of the current build.
- `<base>apps/<bundle-id>/<build>.ipa` - the package (the build is in the name, so a URL never names
  different contents; only the current and the previous build exist). Answers `HEAD` with `200` and
  `Content-Length` (iOS's installer asks for the size first and hangs without it).
- `<base>apps/<bundle-id>/<build>.png` - its icon, when the package has one.
- `<base>apps/<bundle-id>/builds/<build>/manifest.plist` - the previous build's manifest (rollback on
  the device).

## Catalog (the Portal app)

### `GET <base>api/apps`

Every published app by name, with what the catalog shows and the builds devices reported:

```json
{
  "apps": [
    {
      "bundle": "…", "name": "…", "version": "0.1", "build": "12", "notes": "…", "install": "itms-services://…", "page": "https://…",
      "published": "2026-12-05T20:10:00Z",
      "size": 1834522,
      "minOS": "26.0",
      "families": [1, 2],
      "icon": "https://apps.…/apps/<bundle>/12.png",
      "profileExpires": "2027-12-05T10:00:00Z",
      "previous": {"version": "0.1", "build": "11", "notes": null, "published": "…", "install": "itms-services://…"},
      "installs": [{"device": "nXXXX", "build": "11", "at": "2026-12-05T21:00:00Z"}]
    }
  ],
  "device": "nXXXX",
  "devices": [{"id": "nXXXX", "name": "ipad", "os": "iOS", "model": "iPad13,18", "seen": "…"}]
}
```

- Each app is the 200 object of `api/apps/<bundle-id>` plus: `published` (when), `size` (bytes of the
  package), `minOS` (`MinimumOSVersion`, or `null`), `families` (`UIDeviceFamily`: 1 iPhone, 2 iPad; `[]`
  when the package names none), `icon` (its URL, or `null`), `profileExpires` (when the build's embedded
  profile ends: the build no longer launches after it), `previous` (the build before - what
  `devportal rollback` would offer; its `install` link installs it directly - or `null`).
- `installs`: per device the build its update check last reported (`?installed=`) and when. A device
  that never reported the app is not listed (it may not have it, or runs a build from before the
  reports).
- `devices`: every device that reported anything, keyed by `id` (Tailscale's stable node id; `name` is
  its current MagicDNS short name, `model` Apple's identifier such as `iPhone13,4` - empty when Tailscale
  doesn't say). `device` is the asking device's `id`, or `null` when it hasn't reported anything yet.
- Before 2026-12 this answer was `{"apps": [<the 200 object>, …]}`; everything since is added.

### `GET <base>api/profile`

The development profile the builds are signed with:

```json
{
  "expires": "2027-12-05T10:00:00Z",
  "certExpires": "2027-11-30T09:00:00Z",
  "updated": "2026-12-05T10:00:00Z",
  "devices": [{"name": "iPad", "udid": "…", "model": "iPad (10th generation)", "class": "IPAD", "tailnet": null, "apps": ["tools.robs.sofa"]}]
}
```

- `expires` / `certExpires`: the earliest end of the current builds' profiles and of their signing
  certificate (`null` with nothing published). After it the builds no longer launch; publishing new
  builds (with a renewed profile) is the way out.
- `devices`: the account's iOS devices as `devportal devices` last read them (`updated`, or `null`),
  each with the bundle ids whose current build names it (a device missing from an app's list needs a
  rebuild of that app), and its tailnet name when it enrolled through the portal (`null` otherwise).

## More (not used by the apps)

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
