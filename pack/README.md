# How AnyOwl gets to a computer

| File | For whom | Made by |
| --- | --- | --- |
| `AnyOwl-Setup.exe`, `AnyOwl-Setup-arm64.exe` | Windows: download and open it | `build.sh` |
| `AnyOwl-Mac.zip` | Mac: download it and open the application in it | `pack/mac/make.sh`, on a Mac |
| `mac/homebrew/` | `brew install limulidae/anyowl/anyowl`, after the first release | `pack/mac/homebrew/make.sh` |
| `AnyOwl-<version>.msixbundle` | the Microsoft Store | `pack/windows/store/make.ps1`, on Windows |
| `windows/winget/` | `winget install limulidae.AnyOwl` | a draft of what WinGet wants, with the checksums still to be filled in |
| `anyowl-*.tar.gz`, `anyowl-*.zip` | `install.sh`, `install.ps1` | `build.sh` |

Nothing here is sent anywhere by itself: see [Releases](../.github/CONTRIBUTING.md#releases).

**Windows without the Store.** The file for a double click is AnyOwl itself. Outside of its folder it copies itself to `%LOCALAPPDATA%\Programs\anyowl`, starts, and opens the page. It needs no administrator. No company has signed it, so Windows may show "Windows protected your PC"; then it takes **More info** and **Run anyway**. The package in the Store is signed by Microsoft and has no such question.

**Mac.** The application puts one file into `~/.local/bin` and an application AnyOwl to the others. To remove AnyOwl, put that one into the Bin. A release is signed with the owner's Apple developer account and checked by Apple when the secrets for this are there (`pack/mac/make.sh` names them). Without them nobody has signed it, and a Mac refuses it the first time; then it takes **System Settings**, **Privacy & Security**, **Open Anyway**.

**Homebrew.** `mac/homebrew/anyowl.rb` installs the same file. A release writes it into the repository [homebrew-anyowl](https://github.com/limulidae/homebrew-anyowl), where `brew install limulidae/anyowl/anyowl` finds it.

**Not the Mac App Store.** Apple [asks for the App Sandbox](https://developer.apple.com/documentation/security/protecting-user-data-with-app-sandbox) there. A program in it cannot start the Claude Code or Codex that the person has.

**The Store.** The package asks for two rights that Microsoft wants explained: `runFullTrust`, because AnyOwl starts the programs of the AIs that the person has, and `unvirtualizedResources`, because what those programs write belongs to the person and has to stay where they look for it, also without AnyOwl.

`icons/` was drawn from `internal/web/page/icon.svg` with `rsvg-convert`. `pack/looks` puts the icons into the programs.
