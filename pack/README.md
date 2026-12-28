# How AnyOwl gets to a computer

| File | For whom | Made by |
| --- | --- | --- |
| `AnyOwl-Setup.exe`, `AnyOwl-Setup-arm64.exe` | Windows: download and open it | `build.sh` |
| `AnyOwl-Mac.zip` | Mac: download it and open the application in it | `pack/mac/make.sh`, on a Mac |
| `AnyOwl-<version>.msixbundle` | the Microsoft Store | `pack/windows/store/make.ps1`, on Windows |
| `windows/winget/` | `winget install limulidae.AnyOwl` | a draft of what WinGet wants, with the checksums still to be filled in |
| `anyowl-*.tar.gz`, `anyowl-*.zip` | `install.sh`, `install.ps1` | `build.sh` |

Nothing here is sent anywhere by itself: see [Releases](../.github/CONTRIBUTING.md#releases).

**Windows without the Store.** The file for a double click is AnyOwl itself. Outside of its folder it copies itself to `%LOCALAPPDATA%\Programs\anyowl`, starts, and opens the page. It needs no administrator. No company has signed it, so Windows may show "Windows protected your PC"; then it takes **More info** and **Run anyway**. The package in the Store is signed by Microsoft and has no such question.

**Mac.** The application puts one file into `~/.local/bin` and an application AnyOwl to the others. To remove AnyOwl, put that one into the Bin. No company has signed it, so a Mac refuses it the first time; then it takes **System Settings**, **Privacy & Security**, **Open Anyway**. Without that question it needs a paid Apple developer account.

**The Store.** The package asks for two rights that Microsoft wants explained: `runFullTrust`, because AnyOwl starts the programs of the AIs that the person has, and `unvirtualizedResources`, because what those programs write belongs to the person and has to stay where they look for it, also without AnyOwl.

`icons/` was drawn from `internal/web/page/icon.svg` with `rsvg-convert`. `pack/looks` puts the icons into the programs.
