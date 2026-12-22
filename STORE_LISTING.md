# FolderTrace Store listing

A draft to paste into Partner Center. The Store version may differ until it's submitted. Written for 0.2.6, so check it against the app again when 0.3.0 ships.

## Product name

FolderTrace

## Category

Utilities & tools

## Short description

Find out which program each AppData folder belongs to, and which ones are left over from programs you removed.

## Description

AppData fills up with folders from programs and games you uninstalled years ago, often under names that make no sense. FolderTrace tells you which program each folder belongs to, how sure it is, and why.

It looks at what's installed, your game libraries, shortcuts, Windows' record of programs you've run, who signed the programs inside, and small log and settings files, then labels every folder:

In use: the program is still on your PC.
Likely leftover: nothing on your PC uses it anymore.
Not sure: FolderTrace can't tell, so it says so instead of guessing, and Look it up searches the folder's name for you.
Empty: nothing inside, so removing it frees no space and loses nothing.
Windows or shared: Windows folders and caches that you shouldn't touch. These can't be selected for removal.

Every label comes with the reason behind it, so you can decide for yourself. FolderTrace warns you when a folder may hold game saves or sign-ins, and checks Program Files too.

When you're ready, check the leftovers and choose Delete checked. Folders go to the Recycle Bin, so you can put them back. Scanning never changes anything.

FolderTrace is a small native Windows app. It runs entirely on your PC and has no account, ads, or tracking. It only goes online when you click Look it up, which opens a web search for the folder's name in your browser.

More from Second Shift Software: DropTrace (free internet outage logger) and DropTrace Pro at secondshift.software.

## Product features

- Shows which program each AppData and Program Files folder belongs to
- Labels folders In use, Likely leftover, Not sure, Empty, or Windows or shared
- Says why each folder got its label
- Warns about folders that may hold game saves or sign-ins
- Reads Steam, Epic, GOG, Ubisoft Connect, EA app, Riot, Battle.net and Xbox app libraries, and knows games by their code names
- Look it up searches the web for folders it isn't sure about
- Moves checked folders to the Recycle Bin so you can put them back
- Mark labels Right or Wrong, and save the full list as a CSV report
- No account, ads, or tracking

## What's new in this version

Safer labels: fixed several cases where a folder a program still uses could show as Likely leftover or Empty. Folders that only hold links to another drive, folders FolderTrace isn't allowed to read, and installs written with paths like %ProgramFiles% are no longer mistaken for leftovers.
Better detection of scheduled tasks with more than one action or a working folder, Steam games named in logs, and programs with two install entries.
One unreadable file can no longer close the app during a scan, and Windows and loose-file rows can never be removed, even by mistake.

## Search terms

AppData
leftover files
disk cleanup
uninstall leftovers
folder size
free up space
storage cleaner

The Store takes 7 terms, 30 characters each.

## Other wording to choose from (drafted Dec 17, 2026)

The live page showed no short description, search terms or feature list on Dec 17, so these fields are worth filling in either way. "No account, no ads" was checked against the app on Dec 22.

**Short description:** Find out which program every AppData folder belongs to. FolderTrace labels each one In use, Likely leftover or Not sure, shows the reason behind the label, and moves the leftovers you pick to the Recycle Bin. Free, no account, no ads.

**Search terms:** AppData cleaner, leftover files, uninstall leftovers, free up disk space, AppData folder, clean AppData, what is this folder

**Features not in the list above:**

- Checks installed programs, game libraries, shortcuts and publisher signatures
- Windows and shared folders can't be selected for removal
- Also checks Program Files for leftovers

**What's new, short:** Safer labels: FolderTrace is more careful before calling a folder a leftover, and folders that are only links now show as Only links.

## Screenshot captions

1. See what each AppData folder belongs to
2. Warns you before you touch game saves
3. Check the leftovers. They go to the Recycle Bin.
4. Caches and Windows folders stay protected
5. Checks Program Files too

## Links

- Privacy policy URL: https://secondshift.software/foldertrace/privacy.html
- Website: https://secondshift.software
- Support contact: support@secondshift.software

## runFullTrust justification (Submission options)

FolderTrace is a Win32 desktop app packaged as MSIX, so it needs runFullTrust to run. It reads folder names, sizes and dates in the user's AppData and Program Files, plus the installed programs, services and game library files, to show which program owns each folder. It only removes folders the user checks and confirms, and sends them to the Recycle Bin. It has no network code; the only web access is a search link the user clicks.

## Copyright

© 2026 Second Shift Software

## Pricing

Free
