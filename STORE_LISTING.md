# FolderTrace Store listing

Paste each section into the matching field in Partner Center.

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

Every label comes with the evidence behind it, so you can decide for yourself. FolderTrace warns you when a folder may hold game saves or sign-ins, and checks Program Files too.

When you're ready, check the leftovers and choose Delete checked. Folders go to the Recycle Bin, so you can put them back. Scanning never changes anything.

FolderTrace is a small native Windows app. It runs entirely on your PC and has no account, ads, or tracking. It only goes online when you click Look it up, which opens a web search for the folder's name in your browser.

More from Second Shift Software: DropTrace (free internet outage logger) and DropTrace Pro at secondshift.software.

## Product features

- Shows which program each AppData and Program Files folder belongs to
- Labels folders In use, Likely leftover, Not sure, Empty, or Windows or shared
- Explains the evidence behind every label
- Warns about folders that may hold game saves or sign-ins
- Reads Steam, Epic, GOG, Ubisoft Connect, EA app, Riot, Battle.net and Xbox app libraries, and knows games by their code names
- Look it up searches the web for folders it isn't sure about
- Moves checked folders to the Recycle Bin so you can put them back
- Mark labels Right or Wrong, and save the full list as a CSV report
- No account, ads, or tracking

## What's new in this version

New "I use this" button lets you mark a folder as in use, and clears itself later if the program is removed or the folder sits untouched for 6 months.
Inside-the-folder size breakdown shows how much of each folder is cache and logs, programs, or settings, plus a running total of space freed so far.
Fewer "Not sure" folders: now reads scheduled tasks, startup scripts, all Windows services, user-installed Programs folders, and tools on your PATH.
Added a Light / Dark / Match Windows theme switch, Rate & review, and an improved Send feedback menu.
Safer Recycle Bin checks: skips removal if the Recycle Bin is turned off or too small, and stops if you cancel mid-way.

## Search terms

AppData
leftover files
disk cleanup
uninstall leftovers
folder size
free up space
storage cleaner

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
