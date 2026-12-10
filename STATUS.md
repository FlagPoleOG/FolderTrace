# FolderTrace status

One short page on where the app stands. Read it first; update it at the end of each work session.

## Current version and state
- Source on `main`: 0.2.6 (Dec 9, 2026): safer labels from the 0.2.5 review, including PR #2 (in-use folders no longer shown as leftover or empty).
- Which version is live on the Microsoft Store right now: not confirmed here.

## In progress
- 0.2.6 is built and its tests pass. Waiting on Chandler's test on his PC (the five checks).
- Once that passes, 0.2.6 goes to the Store together with the Spanish, Portuguese, German and French listings.

## Next up
- Nothing else is queued in this repo yet.

## Decisions made
- FolderTrace stays free.
- Native Win32 only. No browser engines or WebView.
- Never recycle loose-files or Windows rows, even if checked.
- Test every Store release on a clean Windows install first.
- No GitHub Actions release workflow for now (PR #1 closed Dec 9).
- Commits are made as FlagPoleOG.

## Open questions
- Store version and the result of the 0.2.6 checks (unconfirmed).
- No GitHub releases or tags exist for any version.

## Last updated
2026-12-10
