# FolderTrace status

One short page on where the app stands. Read it first; update it at the end of each work session.

## Current version and state
- Source on `main`: 0.3.0 (Dec 21, 2026): the new look, with the map of folder sizes, Dim the color, and Windows' High Contrast colors. What the labels say and how they're decided hasn't changed from 0.2.6.
- The version without the new look is still 0.2.6 at commit `6dab600`, so it can ship on its own: `git checkout 6dab600`. 0.2.6 (Dec 9, 2026): safer labels from the 0.2.5 review, including PR #2 (in-use folders no longer shown as leftover or empty).
- Which version is live on the Microsoft Store right now: not confirmed here.
- On `main` since 0.3.0, not in a build yet: program paths inside JSON settings files are read right. JSON doubles each backslash and the old code only undid four in a row, so a JSON file that mentions Steam could make Steam look like the owner. 0.2.6 has this bug too, and so did 0.2.5.

## In progress
- 0.3.0 was checked with sample data under Wine at 100% and 200%, in every theme. Still to check on a real PC: the title bar color and window buttons, how Segoe UI fits, a real scan with hundreds of folders, and memory use.
- `docs/screenshot.png`, the README and the Store listing still show 0.2.6. Update them when 0.3.0 ships.
- 0.2.6 is built and its tests pass. Waiting on Chandler's test on his PC (the five checks).
- Once that passes, 0.2.6 goes to the Store together with the Spanish, Portuguese, German and French listings.

## Next up
- Nothing else is queued in this repo yet.

## Decisions made
- FolderTrace stays free.
- Native Win32 only. No browser engines or WebView.
- Full color is standard, and Dim the color is a choice in the ••• menu.
- Never recycle loose-files or Windows rows, even if checked.
- Test every Store release on a clean Windows install first.
- No GitHub Actions release workflow for now (PR #1 closed Dec 9).
- Commits are made as FlagPoleOG.

## Open questions
- Store version and the result of the 0.2.6 checks (unconfirmed).
- No GitHub releases or tags exist for any version.

## Last updated
2026-12-22
