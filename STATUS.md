# FolderTrace status

One short page on where the app stands. Read it first, and update it at the end of each work session. What changed in each version is in [CHANGELOG.md](CHANGELOG.md), and the Store text is in [STORE_LISTING.md](STORE_LISTING.md).

## Now

- **Source on `main`:** 0.3.0 (Dec 21, 2026), the new look plus three fixes. The 0.3.0 test copy has all of it. What the labels say and how they're decided hasn't changed from 0.2.6.
- **0.2.6 can still ship on its own:** `git checkout 6dab600`. It's built and its tests pass. It has the JSON settings bug that `main` has fixed.
- **On the Microsoft Store:** 0.2.5 as of Dec 10, 2026.

## Next

1. **Check 0.3.0 on a real PC.** So far it's only been seen with sample data under Wine, at 100% and 200%, in every theme. Look at the title bar color and window buttons, how Segoe UI fits, a real scan with hundreds of folders, and memory use. In the smallest window, the picked folder's card needs the mouse wheel to show everything.
2. **Do the checks 0.2.6 has been waiting for.** They hold for 0.3.0 too, since the labels are the same:
   - Compare the Likely leftover and Not sure counts with 0.2.5.
   - A program that runs from a folder in AppData without being in Windows' installed list, such as llama.cpp, shows In use.
   - A folder that only holds a junction shows "Only links", not Empty.
   - One throwaway folder goes to the Recycle Bin and comes back. FolderTrace should say "Moved 1 folder". It now looks in the bin to check, and that has only been tried with made-up bin records.
3. **Send it to the Store** with the Spanish, Portuguese, German and French listings, after a test on a clean Windows install.
4. **When 0.3.0 ships,** replace `docs/screenshot.png` and the Store screenshots. They and the Store listing still show 0.2.6.

## Decided

- FolderTrace stays free.
- Native Win32 only. No browser engines or WebView.
- Full color is standard, and Dim the color is a choice in the ••• menu.
- Never recycle loose-files or Windows rows, even if checked.
- Never delete for good. If a folder can't go to the Recycle Bin, leave it alone.
- No lists copied from other projects. A test checks for them.
- Test every Store release on a clean Windows install first.
- No GitHub Actions release workflow for now (PR #1 closed Dec 9).
- Commits are made as FlagPoleOG.

## Known gaps

- **The evidence list isn't on screen.** A folder's card shows why and what to do. The full evidence is only in the CSV from Save report.
- **Windows can still offer a permanent delete.** If it finds it can't recycle a folder after FolderTrace's own checks passed, Windows asks first. If the person says yes, FolderTrace says the folder was deleted for good.
- **No test stops networking code from being added,** though there is none today.
- No GitHub releases or tags exist for any version.

## Last updated

2026-12-22
