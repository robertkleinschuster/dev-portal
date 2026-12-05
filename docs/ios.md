# The Portal app (iOS/iPadOS)

The portal's own native app: the daily way in to the user's self-built apps. It shows every published
app with its icon, version, date and release notes. It installs and updates them, and "Alle
aktualisieren" updates them all. It shows which of the user's devices run which build, the devices in
the development profile and when it runs out. It reports new builds as notifications, and it updates
itself through the portal like every other app. German texts, English code. ObjC/UIKit with the layout
in code. Universal: iPhone and iPad. Bundle id `tools.robs.devportal`.

## Why it lives here

The app is the portal's client. Its contract is `docs/api.md`, and the app and the API change
together: a new field and the screen that shows it go in one commit. The shared update client
`ios/DevPortal/` (DPRelease, DPUpdateCheck, DPProvision, DPNotice; Foundation only) lives here too, as the
**canonical copy**. Other apps (Sofa, Xournal Studio) copy it from here.

## Build (no Xcode, on the 10.9 Mac)

`tools/ios` - the same toolchain as Sofa (its docs/ios.md): clang-22 `--no-default-config`, the iOS 27.2
SDK, `ld64.lld`, `rcodesign`, go-ios for the test iPhone.

```sh
tools/ios profile        # once: App ID + development profile via devportal (every iOS device of the account)
tools/ios test           # Core/ + DevPortal/ unit tests, built for the Mac
tools/ios run            # build, install on the USB-connected test iPhone, launch
tools/ios publish "…"    # build, then devportal publish with release notes
```

- **Deployment target iOS 15.0**, the SDK's lowest. Newer API is a compile error unless guarded
  (`-Werror=unguarded-availability-new`). The guard is `respondsToSelector:`: `@available` needs
  compiler-rt's iOS builtins, which MacPorts' clang lacks.
- `DevPortalURL` comes from `~/.config/dev-portal/portal.json` at build time. The build number is the
  repository's commit count.
- Signing material stays outside the repo: the key and certificate in `~/.config/sofa-ios/dev-key.pem`
  (`PORTAL_SIGNING_PEM`), the profile in `~/.config/dev-portal/profiles/devportal-dev.mobileprovision`
  (`PORTAL_PROFILE`).

## Structure (`ios/`)

- `Core/` - Foundation only, unit-tested on the Mac:
  - `PTCatalog` and `PTProfile`: the API's objects.
  - `PTPortal`: the requests, and what each answer means.
  - `PTState`: the app's knowledge. It reports its own build first, so this device is known, then loads
    the catalog and the profile. It retries with backoff from 1 s up to 60 s, only while in front.
  - `PTCache`: the last answers for offline use, and the known builds.
  - `PTNews`: which builds a notification announces.
- `DevPortal/` - the shared update client (above).
- `UI/` - theme, formats, icon loader (an icon URL names its build, so it is kept for good), cells,
  header, cards, status line, empty states.
- `Screens/` - `PTCatalogScreen` (tab "Apps", with `+Cards`), `PTAppScreen` (an app's page),
  `PTDevicesScreen` (tab "Geräte").
- `App/` - delegates, `PTRoot` (the tabs), `PTInstaller`, `PTNotifications`, `PTBackground`.

## Behaviour

- **Installing** opens `<page>/install` as `x-safari-https://…` (iOS 17+), so it is always Safari, whatever
  the default browser: Firefox or Chrome would open the https page and not hand the redirect to iOS's
  installer. If that URL can't be opened, the app opens the https page, then the itms link
  (`DPRelease installURLs`, `DPOpenInOrder`); the log names the URL opened. Safari comes to the front,
  follows the 302 and asks.
  The app never opens the itms-services link itself: from a foreground app, iOS leaves that install
  pending. A rollback opens `<page>/builds/<build>/install`.
- **Alle aktualisieren** is a queue. iOS asks for each app in Safari, so the app opens one install at a
  time. It opens the next 1.5 s after the Portal is back in front; a card shows which app comes next and
  "Abbrechen". The Portal itself goes last.
- **Which device runs what**: the apps report their own build (`?installed=`, docs/api.md). iOS lets no
  app see the others. An app that never reported is "not reported", never guessed.
- **Offline / not ready**: the last catalog stays on screen. One calm line says "Portal nicht
  erreichbar – Stand vor 5 Min.", and the app asks again by itself.
- **Notifications**: the app asks only from a card in the catalog once it shows apps ("Aktivieren" /
  "Nicht jetzt"), never at launch. `BGAppRefreshTask` `tools.robs.devportal.refresh` (iOS decides when,
  at most every 30 min) loads the catalog and announces the news since the known catalog: one
  notification per app, which replaces the one before. It also sets the badge to the number of updates
  for this device. Whatever was shown in front is not news.
- **Push later**: APNs needs a key the user creates (Apple Developer → Keys), the `aps-environment`
  entitlement in the profile, and a sender in the portal. The app side is one call: on a
  content-available push, `PTBackground checkNow:`. The reading of the news is the same.
- **Its own update**: `DPUpdateCheck` for its own bundle, with a card through `DPNotice`. The same card
  warns 30 days before its profile runs out.

Launch arguments for tests: `-PortalTab devices`, `-PortalApp <bundle id>`.
