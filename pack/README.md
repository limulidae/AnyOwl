# How AnyOwl gets to a computer

| File | For whom | Made by |
| --- | --- | --- |
| `AnyOwl-Setup.exe`, `AnyOwl-Setup-arm64.exe` | Windows: download and open it | `build.sh` |
| `AnyOwl-Mac.zip` | Mac: download it and open the application in it | `pack/mac/make.sh`, on a Mac |
| `mac/homebrew/` | `brew install limulidae/anyowl/anyowl`, after the first release | `pack/mac/homebrew/make.sh` |
| `AnyOwl-<version>.msixbundle` | the Microsoft Store | `pack/windows/store/make.ps1`, on Windows |
| `windows/winget/` | `winget install limulidae.AnyOwl` | `pack/windows/winget/make.sh` |
| `AnyOwl-x64.msi`, `AnyOwl-arm64.msi` | companies: for everyone on a Windows computer | `pack/windows/msi/make.ps1`, on Windows |
| `anyowl-linux-*.deb`, `Packages`, `InRelease` | Ubuntu and Debian: open the package once; updates come with the system's own | `pack/linux/apt/make.sh`, on Linux |
| `anyowl-*.tar.gz`, `anyowl-*.zip` | `install.sh`, `install.ps1` | `build.sh` |

Nothing here is sent anywhere by itself: see [Releases](../.github/CONTRIBUTING.md#releases).

**Windows without the Store.** The file for a double click is AnyOwl itself. Outside of its folder it copies itself to `%LOCALAPPDATA%\Programs\anyowl`, starts, and opens the page. It needs no administrator. No company has signed it, so Windows may show "Windows protected your PC"; then it takes **More info** and **Run anyway**. The package in the Store is signed by Microsoft and has no such question.

**The .msi.** It installs AnyOwl into `Program Files`, starts it for everyone who signs in, and needs an administrator. `msiexec /i AnyOwl-x64.msi /qn` installs it in silence; after an update in silence it starts again at the next sign-in. It is made with WiX 5: from version 6 on, WiX asks everyone who uses its programs to agree to a further contract.

**APT.** The lists that APT reads lie beside the packages in the release on GitHub. The package brings the key and the address with it, so installing it once is enough. What belongs to one person (starting with their desktop, the button of websites) is put into place when they open AnyOwl for the first time.

**Mac.** The application puts one file into `~/.local/bin` and an application AnyOwl to the others. To remove AnyOwl, put that one into the Bin. A release is signed with the owner's Apple developer account and checked by Apple, so a Mac opens it without a warning. `pack/mac/make.sh` names the secrets for this. A file that you make yourself without them is signed by nobody, and a Mac refuses it the first time; then it takes **System Settings**, **Privacy & Security**, **Open Anyway**.

**Homebrew.** `mac/homebrew/anyowl.rb` installs the same file. A release writes it into the repository [homebrew-anyowl](https://github.com/limulidae/homebrew-anyowl), where `brew install limulidae/anyowl/anyowl` finds it.

**Not the Mac App Store.** Apple [asks for the App Sandbox](https://developer.apple.com/documentation/security/protecting-user-data-with-app-sandbox) there. A program in it cannot start the Claude Code or Codex that the person has.

**The Store.** The owner hands in the first version at Partner Center; from then on a release sends the updates (`windows/store/send.mjs`). `windows/store/identity.json` holds the three values that Partner Center shows under **Product identity** once the name is reserved: the name, the publisher (`CN=…`) and the publisher's display name. They are public. The package asks for two rights that Microsoft wants explained: `runFullTrust`, because AnyOwl starts the programs of the AIs that the person has, and `unvirtualizedResources`, because what those programs write belongs to the person and has to stay where they look for it, also without AnyOwl.

The owl is drawn once, in `internal/web/page/icon.svg`. `node pack/icons/draw.mjs` puts it everywhere else, and `pack/looks` puts it into the programs.
