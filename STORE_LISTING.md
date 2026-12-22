# FolderTrace Store listing

A draft to paste into Partner Center. The Store version may differ until it's submitted. Checked against version 0.4.0 on Dec 22, 2026.

## Product name

FolderTrace

## Category

Utilities & tools

## Short description

Find out which program every AppData folder belongs to. FolderTrace labels each one In use, Likely leftover or Not sure, shows the reason behind the label, and moves the leftovers you pick to the Recycle Bin. Free, no account, no ads.

## Description
AppData fills up with folders from programs and games you uninstalled years ago, often under names that make no sense. FolderTrace tells you which program each folder belongs to, how sure it is, and why.

It looks at what's installed, your game libraries, shortcuts, Windows' record of programs you've run, who signed the programs inside, and small log and settings files, then labels every folder:

In use: the program is still on your PC.
Likely leftover: nothing on your PC uses it anymore.
Not sure: FolderTrace can't tell, so it says so instead of guessing, and Look it up searches the folder's name for you.
Empty: nothing inside, so removing it frees no space and loses nothing.
Windows or shared: Windows folders and caches that you shouldn't touch. These can't be selected for removal.

A map shows every folder as a block as big as the room it takes, so the space hogs and the leftovers are easy to spot. Every label comes with the reason behind it, so you can decide for yourself. Many folders also get a tag for the kind of app, such as Tools (Python) or Web browser. FolderTrace warns you when a folder may hold game saves or sign-ins, and checks Program Files too.

When you're ready, check the leftovers and choose Delete checked. Folders go to the Recycle Bin, so you can put them back. Scanning never changes anything.

FolderTrace is a small native Windows app. It runs entirely on your PC and has no account, ads, or tracking. Nothing in it goes online by itself. Look it up opens a web search for the folder's name in your browser, and that and the other links only open when you click them.

More from Second Shift Software: DropTrace (free internet outage logger) and DropTrace Pro at secondshift.software.

## Product features
- Shows which program each AppData and Program Files folder belongs to
- A map of what's using the space, with leftovers standing out
- Labels folders In use, Likely leftover, Not sure, Empty, or Windows or shared
- Says why each folder got its label
- Tags folders by kind of app, such as Web browser or Game, when it's clear
- Warns about folders that may hold game saves or sign-ins
- Reads Steam, Epic, GOG, Ubisoft Connect, EA app, Riot, Battle.net and Xbox app libraries, and knows games by their code names
- Look it up searches the web for folders it isn't sure about
- Moves checked folders to the Recycle Bin so you can put them back
- Mark labels Right or Wrong, and save the full list as a CSV report
- No account, ads, or tracking

## What's new in this version
A new look, with a map of what's using the space. Every folder is a block as big as the room it takes, and leftovers stand out.
New tags say what kind of app a folder belongs to, such as Tools (Python), Web browser or Game. You can search for them too.
Safer labels: folders that only hold links, folders FolderTrace isn't allowed to read, and installs written with paths like %ProgramFiles% are no longer mistaken for leftovers.
Better detection of scheduled tasks, Steam games named in logs, and program paths in settings files.
Game saves are only mentioned when there are real signs of a game.
FolderTrace now checks the Recycle Bin after each removal, and tells you if Windows deleted a folder for good instead.

## Search terms

AppData cleaner
leftover files
uninstall leftovers
free up disk space
AppData folder
clean AppData
what is this folder

The Store takes 7 terms, 30 characters each.

## Screenshot captions
1. See what each AppData folder belongs to, and how much room it takes
2. Warns you before you touch game saves
3. Check the leftovers. They go to the Recycle Bin, so you can put them back.
4. Tags say what kind of app a folder is for, and in-use folders say what to do instead
5. Caches and Windows folders stay protected
6. Checks Program Files too

## Links

- Privacy policy URL: https://secondshift.software/foldertrace/privacy.html
- Website: https://secondshift.software
- Support contact: support@secondshift.software

## runFullTrust justification (Submission options)

FolderTrace is a Win32 desktop app packaged as MSIX, so it needs runFullTrust to run. It reads folder names, sizes and dates in the user's AppData and Program Files, plus the installed programs, services and game library files, to show which program owns each folder. It only removes folders the user checks and confirms, and sends them to the Recycle Bin. It has no network code; the only web access is a search and a few links that open in the browser when the user clicks them.

## Copyright

© 2026 Second Shift Software

## Pricing

Free
