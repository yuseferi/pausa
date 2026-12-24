# Ruhzeit Privacy Policy

**Last updated: December 24, 2026**

Ruhzeit is a local-first break reminder. **We do not collect, transmit, sell, or share any personal data.** There is no account, no telemetry, no analytics, no crash reporting, no advertising, and no tracking SDK.

## What Ruhzeit does not collect

- No accounts, names, email addresses, or sign-in
- No analytics, usage metrics, telemetry, or event tracking
- No crash reports or diagnostics sent off your Mac
- No advertising or third-party tracking SDKs
- No health, activity, screen, microphone, camera, or browsing data uploaded anywhere
- No background network requests

## What stays on your Mac

Everything Ruhzeit knows is stored locally in your user Library:

| Data | Location | Purpose |
|---|---|---|
| Settings | `~/Library/Application Support/Ruhzeit/config.json` | Your schedule and preferences |
| Break history | `~/Library/Application Support/Ruhzeit/stats.ndjson` | Local daily break counts, durations, and streaks |
| Logs | `~/Library/Logs/Ruhzeit/ruhzeit.log` | Local troubleshooting logs (delete anytime) |

None of these files leave your Mac. You can inspect, edit, or delete them whenever you like. Deleting them resets Ruhzeit.

## Network access

Ruhzeit makes **one optional network request**, only when you click **Check for updates**:

- It asks the GitHub Releases API for the latest Ruhzeit release
- The only thing sent is a standard User-Agent (`ruhzeit-update-check/<version>`)
- No identifiers, accounts, analytics, or personal data are included
- Nothing is sent automatically, in the background, or at launch

The rest of the app works fully offline.

## How busy detection works locally

All busy and idle detection happens on your Mac and is never transmitted:

- **Microphone in use** — checks via CoreAudio whether an input device is currently in use; it never records or listens to audio
- **Now Playing / media** — checks the system's current media playback state
- **Browser tab** — when a supported browser is frontmost, a short read-only AppleScript lookup reads the active tab URL to recognize video/meeting sites; the URL is not sent anywhere
- **Idle time** — uses macOS idle time to understand whether you stepped away
- **Frontmost app** — remembers which app you were in so focus can be restored after a break

These signals are used in memory to pause/resume the timer. Local logs may contain short diagnostic details (for example a busy label or browser hostname) to help troubleshoot detection, but they remain on your Mac and are never uploaded.

## Website

The Ruhzeit landing page at <https://yuseferi.github.io/ruhzeit/> is a static site with no analytics or tracking scripts by default. GitHub hosts the page and may process standard request logs under GitHub's own privacy policy.

## Distributing Ruhzeit

Ruhzeit is distributed through GitHub Releases and the Homebrew tap `yuseferi/homebrew-ruhzeit`. Downloading from GitHub, Homebrew, or your browser is subject to those services' own privacy policies. Ruhzeit itself does not receive that information.

## Changes and contact

If this policy changes, the updated version will be committed to this repository with a new date. If you find anything that contradicts these guarantees, please report it privately via [GitHub Security Advisories](https://github.com/yuseferi/ruhzeit/security/advisories/new) or open an issue.
