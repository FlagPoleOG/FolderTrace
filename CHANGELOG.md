# FolderTrace changelog

Newest first.

## 0.5.0 (not released yet)

- **FolderTrace now speaks Simplified Chinese.** It follows your Windows display language. Open the ••• menu to choose Automatic, English or 简体中文. Changing the display language starts a new scan.
- Search for app types in Chinese or English when using Chinese. Saved reports keep their English headings, status, confidence and kind names. Reasons and advice follow your language choice.
- FolderTrace skips its own settings folder when scanning AppData.

## 0.4.0 (not released yet)

- **Folders say what kind of app they belong to,** such as Tools (Python), Web browser or Game (Unity). The tag sits beside the name on the folder's card, search finds it, and the CSV report has a Kind column. It comes from what's inside the folder, a trimmed copy of Microsoft's public winget app list that's built in, and what programs say about themselves. Clear contents are enough alone. Anything weaker needs a second clue, and when clues disagree there's no tag.
- A tag never changes a folder's label or whether it can be removed, and working it out sends nothing off the PC.
- **"Game saves" only shows up when there are signs of a game.** Python packages come with test files that look like saves, so uv's folder was said to hold some. A plain "save" folder in some other program now says "Saved data". Both still warn you to make a backup first.
- The line under a folder's name and the "Inside" line now list the same things, and "Inside" counts saves.
- uv's card says what uv is and gives its own command for clearing space, since uv says never to delete files in its cache by hand.

## 0.3.2 (not released yet)

- **A small repaint can't spoil the next full one anymore.** When Windows asked for one corner of the window, GDI+ could keep that corner's limits, so later drawing outside it went missing and old shapes stayed on screen. Every drawing now starts from a clean state. New tests copy how GDI+ behaves on a real PC.

## 0.3.1 (not released)

- **The words in the folder list are where they belong.** On a real PC they were drawn too low, and sometimes to the side, so rows covered each other. The list paints through a buffer that starts under its headings, and GDI+ sets that starting point back while it draws. Rows are now drawn on their own and copied into the list.
- The label over the map isn't cut short anymore, and it stays off the line above the map.

## 0.3.0 (test copy only, not released)

- **A new look, with a map of what's using the space.** Every folder is a block as big as the room it takes, and leftovers stand out as white folders.
- The list shows each folder's path and a size bar, and the picked folder gets its own card with why and what to do.
- Dim the color, and support for Windows' High Contrast colors.
- The labels haven't changed.
- **It says so when Windows deletes a folder for good.** Windows can offer that when the Recycle Bin can't take a folder. FolderTrace used to say it went to the Recycle Bin anyway. Now it checks the bin, and also says when a folder was already gone.
- **Program paths inside JSON settings files are read right.** JSON doubles each backslash, and the old code only undid four in a row, so a JSON file that mentions Steam could make Steam look like the owner, and game paths weren't cut to the game's own folder.
- Buttons redraw cleanly when they move.

## 0.2.6 (Dec 9, 2026)

Safer labels, from a review of 0.2.5 (pull request 2).

- A folder that only holds a junction or links is no longer called Empty. Deleting one could cut a program off from its data.
- A folder FolderTrace isn't allowed to look inside is never Likely leftover, and "access denied" counts as "it's there".
- Installs written with paths like `%ProgramFiles%` are no longer marked broken, and two install entries with the same name share their paths.
- A folder whose own program is still there is In use, even when its logs also mention an uninstalled app.
- Scheduled tasks with more than one action, a working folder, or a script are read right. So are Steam games named in logs.
- Only shortcuts in the real Windows folder are skipped.
- One unreadable file marks that folder Not sure instead of closing the app.
- Loose-files and Windows rows can never be removed, even by mistake.

## 0.2.5 (Dec 5, 2026)

- Deleted folders leave the list right away, with a short wait for ones Windows is still clearing.

## 0.2.4 (Dec 1, 2026)

- Says when an installed program is hidden from Settings > Apps.
- Counts more cache folders, and says that cache may come back after a cleanup.

## 0.2.3 (Nov 27 to 30, 2026)

- "I use this" marks, startup tasks and services, user Programs folders and tools on PATH.
- Safer Recycle Bin moves: a folder that can't go there is left alone.
- What's inside each folder, a count of space freed, and a theme choice.
- Rate & review, Send feedback, and one question after the first cleanup, asked once ever.

## 0.2.2 (Nov 18 to 23, 2026)

- The Empty label.
- Matching by who signed a program and by company, more run history, and more game launchers.
- Look it up.
- Safer saves, with a backup copy.
- Links moved to secondshift.software.

## 0.2.1 (Nov 12, 2026)

- First source here.
