# FolderTrace status

One short page on where the app stands. Read it first, and update it at the end of each work session. What changed in each version is in [CHANGELOG.md](CHANGELOG.md), and the Store text is in [STORE_LISTING.md](STORE_LISTING.md).

## Now

- **Source on `main`:** 0.3.1 (Dec 22, 2026), the new look plus a fix for the list on real PCs. The 0.3.1 test copy has all of it. What the labels say and how they're decided hasn't changed from 0.2.6.
- **0.2.6 can still ship on its own:** `git checkout 6dab600`. It's built and its tests pass. It has the JSON settings bug that `main` has fixed.
- **On the Microsoft Store:** 0.2.5 as of Dec 10, 2026.

## Next

1. **Check 0.3.1 on a real PC.** Chandler's pictures of 0.3.0 at about 175% showed the title bar, the fonts and a scan of 653 folders working, but the words in the list in the wrong place. 0.3.1 fixes that. It was checked under Wine with the same fault made on purpose, at 100% to 200%, but not yet on a real PC. Memory use still needs a look. The strip behind the list's scroll bar is Windows' own gray, a little off from the background. In the smallest window, the picked folder's card needs the mouse wheel to show everything.
2. **Do the checks 0.2.6 has been waiting for.** They hold for 0.3.1 too, since the labels are the same:
   - Compare the Likely leftover and Not sure counts with 0.2.5.
   - A program that runs from a folder in AppData without being in Windows' installed list, such as llama.cpp, shows In use.
   - A folder that only holds a junction shows "Only links", not Empty.
   - One throwaway folder goes to the Recycle Bin and comes back. FolderTrace should say "Moved 1 folder". It now looks in the bin to check, and that has only been tried with made-up bin records.
3. **Send it to the Store** with the Spanish, Portuguese, German and French listings, after a test on a clean Windows install.
4. **When 0.3.1 ships,** replace `docs/screenshot.png` and the Store screenshots. They and the Store listing still show 0.2.6.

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
