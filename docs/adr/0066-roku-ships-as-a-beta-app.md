# 0066. Roku ships as a beta app, signed with one dev key

- Status: Accepted
- Date: 2026-12-11

## Context
Skein for Roku runs only by sideloading. Each viewer needs developer mode and the installer password.

A public app must pass Roku certification and appear in the Streaming Store. Skein has no server of its own to certify against, because each person runs their own. Certification waits until the app is stable.

Roku's Developer Dashboard offers beta apps for testing without certification. A tester installs one with an access code. A beta app is deleted 120 days after you create it. An account holds 10 beta apps. Each beta app has 20 testers.

A package is signed with a key stored on the Roku that makes it. Its Dev ID names that key. A package signed with another key counts as another app and loses the registry data of the first, such as the saved sign-ins.

## Decision
1. Skein for Roku ships as a beta app in the Developer Dashboard. A public app waits for a later ADR.
2. One signing key signs every package. The signed `.pkg` and its password are the backup of that key, and are kept outside the repository.
3. A package for sharing comes from `make roku-release`. It holds no default server address.
4. The `roku/vX.Y.Z` tag sets the package version (ADR 0062). Each upload raises it.

## Consequences
- Up to 20 people install with an access code. No developer mode is needed.
- Every 120 days someone creates a new beta app and sends a new access code. Testers lose access to the old app on that day.
- Losing the key and the `.pkg` makes the next package a different app. Testers install it again and lose their sign-ins.
- A package is made by hand on a Roku linked to the developer account. CI does not make it.
- Going public needs certification, a privacy policy URL and a support URL. That is a new ADR.
