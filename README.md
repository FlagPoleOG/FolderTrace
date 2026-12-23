# FolderTrace

FolderTrace tells you which program each AppData folder belongs to, so you can find the ones left over from programs you uninstalled.

[Get it free on the Microsoft Store](https://apps.microsoft.com/detail/9NG4J9PKM2WC)

## Quick start

1. Install FolderTrace free from the [Microsoft Store](https://apps.microsoft.com/detail/9NG4J9PKM2WC).
2. Open it from the Start menu. It starts scanning right away.
3. When the scan finishes, you see your likely leftover folders, biggest first, each with the reason for its label.

![FolderTrace showing leftover AppData folders](docs/screenshot.png)

*The screenshot uses the built-in demo with sample data.*

## Language

FolderTrace follows the Windows display language. It uses Simplified Chinese for zh-CN, zh-SG and zh-Hans, and English otherwise. Open **•••** to choose Automatic, English or 简体中文. Changing languages starts a new scan and clears the checkboxes. FolderTrace remembers the choice in `%LOCALAPPDATA%\FolderTrace\settings.json`.

Search finds kind tags in both English and the current language. CSV reports use UTF-8 with a BOM for Excel. Column names, labels and kind tags stay in English. Reasons and advice use the selected language.

## What it does

FolderTrace looks at what's installed, your game libraries, shortcuts, Windows' record of programs you've run, and small log and settings files. Then it labels every folder:

- **In use:** the program is still on your PC.
- **Likely leftover:** nothing on your PC uses it anymore.
- **Not sure:** FolderTrace can't tell, so it says so instead of guessing.
- **Empty:** nothing inside, so removing it frees no space and loses nothing. A folder that only holds links to another place shows "Only links" and isn't called empty.
- **Windows or shared:** Windows folders and caches. These can't be selected for removal.

When it's clear enough, the folder also gets a tag for the kind of app it belongs to, such as Tools (Python) or Web browser. Search finds tags too. A tag is only a description and never changes the label.

Every label says why. Save report puts the full evidence for every folder in a CSV file. FolderTrace also checks Program Files.

## Safety

- Scanning never changes anything.
- Folders are only removed when you check them and choose Delete checked, and they go to the Recycle Bin so you can put them back. If a folder can't go there (the bin is off, or the folder is too big for it), FolderTrace leaves it alone and says why.
- It warns you when a folder may hold game saves or sign-ins, and never opens browser data or files in folders tied to logins.
- It runs entirely on your PC. No account, ads, or tracking, and no code that goes online. Links and Look it up open in your browser, and only when you click them. Look it up searches for the folder's name, never its full path.

The tests in `core_test.go` enforce this. They fail if the app code calls a delete, rename, or registry-write function anywhere except the Recycle Bin code, and they check that a scan leaves the disk unchanged.

## Build it yourself

You need Go 1.24 or newer. The Store builds use Go 1.27.4.

```
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w -H=windowsgui" -o FolderTrace.exe .
go test ./...
```

`packaging/build-msix.sh` builds the Microsoft Store package. Build with `-tags demo` to get the demo with sample data.

The list of app names in `winget.dat` is rebuilt with `go run -tags genwinget`. The steps are at the top of `winget_gen.go`.

To add a translation, copy `lang/en.json` to a new file in the same directory named for the language tag. Set the native menu name, the Windows display language prefixes to match and the spacing between sentences. Translate the messages, keeping the keys and format arguments. Use `%[2]s` and `%[1]s` to reverse two string arguments. Rebuild to include the new language.

## Feedback

What changed in each version is in [CHANGELOG.md](CHANGELOG.md).

Found a bug or a folder with the wrong label? [Send feedback](https://secondshift.software/feedback/?app=foldertrace) or open an issue here.

## Privacy

[FolderTrace privacy policy](https://secondshift.software/foldertrace/privacy.html)

## More from Second Shift Software

FolderTrace is made by one person as [Second Shift Software](https://secondshift.software). Also check out [DropTrace](https://github.com/FlagPoleOG/DropTrace), a free internet outage logger.

## License

MIT

The headings use [Archivo](https://github.com/Omnibus-Type/Archivo), under the SIL Open Font License (`fonts/OFL.txt`).

App names and kinds come partly from Microsoft's [winget-pkgs](https://github.com/microsoft/winget-pkgs) list, under the MIT License (`licenses/winget-pkgs.txt`).
