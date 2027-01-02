# Flow Android — Plan for approval

Date: 19 December 2026 (revised)
Status: implemented (M0–M3 code written, debug APK build verified; phone test pending).
Decision: **native Android app, no iOS for now.**

---

## 1. Goal

A real Android app for Flow. It must look and feel like a 2026 product, not
a web page in a wrapper. The owner will install it on a real Android phone
and test it there.

Phone target: **Android 6.0 and newer** — the same minimum as WhatsApp today
(per WhatsApp's help page, December 2026). This covers almost every Android
phone in use.

## 2. Technology

**Native Android with Kotlin and Jetpack Compose.**

- Jetpack Compose is Google's current UI toolkit. Material 3 base with our
  own Flow styling, so it does not look like a stock Android template.
- One codebase, one build. Produces a real APK file.
- The app talks to the existing Go API with the same endpoints and login
  flows as the website. No business logic in the app.
- Min SDK 23 (Android 6.0), target SDK 35.
- Later (not in this release): Play Store listing, push via Firebase.

What the build machine needs (currently missing, must be installed):

- JDK 17 (the machine has Java 8 only).
- Android command-line SDK: platform-tools, android-35 platform, build-tools.
- Gradle wrapper (downloads itself on first build).

All can install under the user folder with no admin rights. First build
will take a while because of the downloads.

## 3. How the phone reaches the API during testing

The Go API runs on the dev machine. The phone needs to reach it. Two ways:

1. **USB cable (best):** enable USB debugging on the phone, plug it in,
   then `adb reverse tcp:8080 tcp:8080`. The phone sees the API at
   `http://localhost:8080`. Works with no firewall change.
2. **Same Wi-Fi:** phone calls the PC address (`http://192.168.x.x:8080`).
   The Windows firewall must allow port 8080.

The app will have a server address in its developer settings (default from
the build), so we can switch between USB and Wi-Fi without a rebuild.
Debug builds allow plain HTTP. Release builds will require HTTPS.

## 4. Design direction

- Flow brand, made for Android: Material 3 with our own colors and shape.
  Indigo and lime accents from the Flow site, warm neutral surfaces, light
  and dark theme that follows the phone.
- Phone-first layout: bottom navigation, one-hand reach, large touch
  targets, bottom sheets instead of pop-up windows, pull to refresh,
  Android back gesture, edge-to-edge with safe areas for notch and gesture
  bar.
- Fast on low-end phones: light screens, no heavy charts, smooth lists with
  lazy loading.
- Real Android touches: splash screen, app icon (adaptive icon), haptic
  feedback, native date picker, share sheet for payslip PDF, camera/gallery
  picker for receipt photos.

## 5. Screens (first release)

Bottom tabs: **Home · Waiting · Me**, plus Flow chat (Time and Pay live under More).

1. **Sign in** — email and password, stay signed in (refresh token in
   Android encrypted storage), forgot password, invitation accept, switch
   company (org switcher).
2. **Today** — greeting, clock status and live timer, what needs you,
   leave balance summary, next payday, shortcut to Flow chat.
3. **Time** — big clock in / clock out button, live timer, today's punches,
   this week total, timesheet list with submit. Punches made offline are
   queued and sent when the phone is online again, with safe retry so a
   retry never records a double punch.
4. **Leave** — balances per leave type, request form (type, dates, reason),
   my requests with status; managers see team requests and approve or
   reject with a note.
5. **Pay** — payslip list, payslip detail (earnings, deductions, net,
   employer lines), open or share the PDF, year-to-date totals.
6. **Waiting** — everything that needs a decision: leave requests, bills to
   approve, approved bills to post, agent changes, alerts. Open a row for
   the brief and details, approve or reject in place.
7. **Me** — profile, phone and emergency contact edit, bank change request
   (last 4 digits only), documents and expiry, theme, sign out.
8. **Flow chat** — talk to the agent, approval cards inside the chat,
   attach photos and files from the phone.

## 6. Backend work needed

Most endpoints already exist. Small additions only:

- **Idempotent clock punches**: accept a client-generated punch ID so an
  offline retry can never create a second punch.
- **Compact list shapes** if a mobile list pulls too much data (measure
  first, add only if needed).

Push notifications (Firebase Cloud Messaging) need a Firebase project and
a service account file. That is a later phase after the app is approved.

## 7. Phases

Each phase ends with a passing build check. From M0 on, every phase gives
an APK you can install on your phone.

| Phase | Work | Done when |
|---|---|---|
| M0 | Install build tools (JDK 17, Android SDK), create `apps/android` project, Flow theme, navigation, sign in with refresh, server setting, APK build | APK installs on your phone and signs in to the API |
| M1 | Today, Time (clock in/out, punches, timesheets, offline queue), Leave (request + balances), Pay (payslips + PDF share), Me | A staff member can do a full day on the phone |
| M2 | Waiting/approvals, leave decisions for managers, team view, bill and agent approval cards | A manager can clear their queue from the phone |
| M3 | Flow chat on mobile, camera upload, idempotent clock punches | Chat and approvals work from the phone |
| M4 | Polish: empty and error states, accessibility pass, dark mode pass, real phone check, release-signed APK, docs in `docs/LAUNCH.md` | Signed APK checked on your phone |

Size: about 6 to 7 working days, plus tool download time.

## 8. Build, install and release

### On a computer

Needs JDK 17 and the Android SDK (platform 35, build-tools 35).

```bash
cd apps/android
./gradlew assembleDebug        # debug APK (plain HTTP allowed)
./gradlew assembleRelease      # release APK (HTTPS only unless signed config says otherwise)
./gradlew testDebugUnitTest    # unit tests
```

The debug APK is at `apps/android/app/build/outputs/apk/debug/app-debug.apk`.

Set the server addresses at build time:

```bash
./gradlew assembleDebug \
  -Pflow.apiBaseUrl=https://flow.your-domain.com \
  -Pflow.agentBaseUrl=https://agent.your-domain.com
```

The default is the Vercel deployment:

- API: `https://xen-flow-api.vercel.app`
- Agent: `https://xen-flow-agent.vercel.app`

For a local test, override both with `http://localhost:8080` and
`http://localhost:8199`. The local API works on a USB test phone when you
forward the ports (no firewall change, no admin rights):

```bash
adb reverse tcp:8080 tcp:8080
adb reverse tcp:8199 tcp:8199
```

For a Wi-Fi test, build with the PC address, for example
`-Pflow.apiBaseUrl=http://192.168.1.20:8080`, allow ports 8080 and 8199
through the Windows firewall, and keep the phone on the same network.

You can also change it on the sign-in screen (server button next to the
logo). Debug builds allow `http://` for local testing; release builds need
an HTTPS address (or a debug-signed build for a quick phone test).

### Release signing

Create a keystore once and keep it safe (losing it means you cannot update
the app on phones that already have it):

```bash
keytool -genkeypair -v -keystore flow-release.jks -alias flow \
  -keyalg RSA -keysize 2048 -validity 10000
```

Add these GitHub repository secrets for signed tag builds:

- `ANDROID_KEYSTORE_BASE64` — base64 of `flow-release.jks`
  (`base64 -w0 flow-release.jks`).
- `ANDROID_KEYSTORE_PASSWORD`, `ANDROID_KEY_ALIAS`, `ANDROID_KEY_PASSWORD`.

And two repository variables:

- `FLOW_API_URL` — the public HTTPS URL of the Go API
  (default `https://xen-flow-api.vercel.app`).
- `FLOW_AGENT_URL` — the public HTTPS URL of the agent service
  (default `https://xen-flow-agent.vercel.app`).

### Install on a phone

1. Push a tag `android-v1.0.0` (or run the Android workflow by hand and
download the `flow-android-debug` artifact).
2. On the phone open the GitHub Release and download `flow-android.apk`.
3. Tap the file. Android asks once to allow installs from this app; allow
   it, then tap Install.

Minimum Android version: 6.0 (API 23).

### Backend additions shipped with the app

- `POST /v1/clock/in` accepts `client_ref`; duplicates are ignored through
  migration `0041_mobile_clock_idempotency.sql`.
- `GET /v1/me/payslips` returns the signed-in employee's payslips.

Run `npm run migrate` before using the app against a database that does not
have migration 0041 yet.

## 9. Checks

- `./gradlew assembleDebug` passes and produces an APK.
- Go build and existing API tests still pass (no endpoint regressions).
- You test on your phone: install, sign in, clock in, request leave, open a
  payslip, approve an item, chat.
- I will report honestly what I could not check myself.

## 10. What we will NOT do in this release

- No iOS app.
- No Play Store submission yet. The APK is installed directly on the phone.
- No full ERP on the phone (journal entries, chart of accounts, complex
  settings stay on the web; the agent can still do them from chat).
- No push notifications yet (needs Firebase setup).
- No face recognition on clock-in.

## 11. Decisions taken (approved)

1. **Stack:** native Android, Kotlin + Jetpack Compose.
2. **Tools:** installed under the user folder (JDK 17, Android SDK, Gradle 8.11.1).
3. **Delivery:** GitHub Actions build + GitHub Releases APK link; no USB needed.
4. **Scope:** all screens in section 5, including Flow chat.
5. **Brand:** Flow colors and logo mark from the web app.
6. **iOS and push notifications:** later.
