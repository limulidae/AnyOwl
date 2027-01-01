# How AnyOwl gets to a computer

| File | For whom | Made by |
| --- | --- | --- |
| `AnyOwl-x64.msi`, `AnyOwl-arm64.msi` | Windows: download and open it. `install.ps1` and WinGet use the same file | `pack/windows/msi/make.ps1`, on Windows |
| `AnyOwl-Mac.zip` | Mac: download it and open the application in it | `pack/mac/make.sh`, on a Mac |
| `mac/homebrew/` | `brew install --cask limulidae/anyowl/anyowl` | `pack/mac/homebrew/make.sh` |
| `AnyOwl-<version>.msixbundle` | the Microsoft Store | `pack/windows/store/make.ps1`, on Windows |
| `windows/winget/` | `winget install limulidae.AnyOwl` | `pack/windows/winget/make.sh`; `send.sh` hands it in at Microsoft's list |
| `anyowl-linux-*.deb`, `Packages`, `InRelease` | Ubuntu and Debian: open the package once; updates come with the system's own | `pack/linux/apt/make.sh`, on Linux |
| `anyowl-linux-*.rpm`, `linux/rpm/repodata/` | Fedora, Red Hat, openSUSE and their relatives: install the package once; updates come with the system's own | `pack/linux/rpm/make.sh`, on Linux |
| `linux/homebrew/` | Linux with Homebrew: `brew install limulidae/anyowl/anyowl` | `pack/linux/homebrew/make.sh` |
| `anyowl-*-1-*.pkg.tar.zst`, `anyowl-*.db`, `anyowl.asc` | Arch Linux: add the source once; updates come with the system's own | `pack/linux/pacman/make.sh`, on Linux |
| `linux/aur/` | Arch Linux, from the Arch User Repository: `yay -S anyowl-bin`, once new accounts there open again | `pack/linux/aur/make.sh` |
| `anyowl-*.tar.gz` | `install.sh` | `build.sh` |

Nothing here is sent anywhere by itself: see [Releases](../.github/CONTRIBUTING.md#releases).

**Windows.** The .msi asks one question: only for you, or for everyone on this computer. Only the second one needs an administrator. `msiexec /i AnyOwl-x64.msi /qn` installs it only for you, and `ALLUSERS=1` on the same line for everyone. An update stays where the last version is. Windows starts AnyOwl at sign-in and removes it, so the program writes nothing of that itself. No company has signed the file, so Windows may show "Windows protected your PC"; then it takes **More info** and **Run anyway**. The package in the Store is signed by Microsoft and has no such question. The .msi is made with WiX 5: from version 6 on, WiX asks everyone who uses its programs to agree to a further contract.

**APT.** The lists that APT reads lie beside the packages in the release on GitHub. The package brings the key and the address with it, so installing it once is enough, and removing it takes both away. What belongs to one person (starting with their desktop, the button of websites) is put into place when they open AnyOwl for the first time.

**RPM.** It works like APT, with two differences. The packages themselves are signed too. And the lists need a folder, which a release does not have, so a release writes them into `linux/rpm/repodata/` here, once its files are out. openSUSE installs only what it can check, so a person tells it the key first (INSTALL.md).

**Mac.** The application puts one file into `~/.local/bin` and an application AnyOwl to the others. To remove AnyOwl, put that one into the Bin. The same file and the same application are what the one line and Homebrew install, so there is one AnyOwl however it came. A release is signed with the owner's Apple developer account and checked by Apple, so a Mac opens it without a warning. `pack/mac/make.sh` names the secrets for this. A file that you make yourself without them is signed by nobody, and a Mac refuses it the first time; then it takes **System Settings**, **Privacy & Security**, **Open Anyway**.

**Homebrew.** `mac/homebrew/anyowl.rb` installs the same file. A release writes it into the repository [homebrew-anyowl](https://github.com/limulidae/homebrew-anyowl), where `brew install --cask limulidae/anyowl/anyowl` finds it. The same repository holds `linux/homebrew/anyowl.rb` as `Formula/anyowl.rb`, for Homebrew on Linux, where `brew install limulidae/anyowl/anyowl` finds it. That is why the Mac line names the cask. On Linux, AnyOwl starts itself at sign-in as it does however it came, and names the link that Homebrew keeps pointing at the newest version, so an update does not break it. There is no second service beside that one.

**Arch Linux.** AnyOwl keeps a source of its own: the folder of the newest release, where the packages, the lists that pacman reads (one for each kind of processor, since a list may not hold the same package twice) and the key lie side by side. The source a person adds names that folder, so it always says what the newest version is. The package and the list are signed with the same key as for APT and RPM, and a person tells pacman once that the key may be trusted (INSTALL.md). The package for the Arch User Repository, in `linux/aur/`, is made too. New accounts there are closed for now, so a release sends it only once the secret `AUR_KEY` is there.

**Not the Mac App Store.** Apple [asks for the App Sandbox](https://developer.apple.com/documentation/security/protecting-user-data-with-app-sandbox) there. A program in it cannot start the Claude Code or Codex that the person has.

**The Store.** The owner hands in the first version at Partner Center: the workflow "store-package" makes that file; from then on a release sends the updates (`windows/store/send.mjs`). `windows/store/identity.json` holds the three values that Partner Center shows under **Product identity** once the name is reserved: the name, the publisher (`CN=…`) and the publisher's display name. They are public. The package asks for two rights that Microsoft wants explained: `runFullTrust`, because AnyOwl starts the programs of the AIs that the person has, and `unvirtualizedResources`, because what those programs write belongs to the person and has to stay where they look for it, also without AnyOwl.

The owl is drawn once, in `internal/web/page/icon.svg`. `node pack/icons/draw.mjs` puts it everywhere else, and `pack/looks` puts it into the programs.
