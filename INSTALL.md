# Install AnyOwl

[Windows](#windows) · [Mac](#mac) · [Linux](#linux)

## Windows

For Windows 10 and 11. Choose one way, and only one. The Store puts AnyOwl in a place of its own, and the other three ways all put it in the same place, so either take the Store, or take one of the other three. Taking the Store and another way leaves you with AnyOwl twice. The Store is the easiest:

**Either the Store:**

[![Store: From Microsoft](docs/images/store.svg)](https://apps.microsoft.com/detail/9P47D3XTPWPW)

**Or one of these three:**

[![Download: A file to open](docs/images/windows-download.svg)](https://github.com/limulidae/AnyOwl/releases/latest/download/AnyOwl-x64.msi) [![PowerShell: One line to copy](docs/images/powershell.svg)](#powershell) [![WinGet: Not ready yet](docs/images/winget.svg)](#winget)

### Microsoft Store

1. Press **Store** above. The page of AnyOwl in the Microsoft Store opens. Install it there. It is free.
2. When it is ready, open **AnyOwl** from the Start menu. The [AnyOwl page](#what-you-see-next) opens in your browser.

Windows brings it up to date by itself.

Did you install AnyOwl in another way before? Then stay with that one, or [remove it](#remove-anyowl) first. Otherwise you have AnyOwl twice.

### Download for Windows

1. Press **Download** above. If your browser warns you about the file, choose to keep it.
2. Open the file. No company has signed it yet, so Windows may say "Windows protected your PC". Press **More info**, then **Run anyway**.
3. A small window opens. Press **Only for me**.
4. The [AnyOwl page](#what-you-see-next) opens in your browser. Later you find it in the Start menu.

Does your computer have an ARM processor? Then [download this file](https://github.com/limulidae/AnyOwl/releases/latest/download/AnyOwl-arm64.msi) instead.

### PowerShell

1. Open the Start menu, type **PowerShell**, and press Enter. A window for text opens.
2. Copy this line, paste it there, and press Enter:

```powershell
irm https://raw.githubusercontent.com/limulidae/AnyOwl/main/install.ps1 | iex
```

After a short time, the [AnyOwl page](#what-you-see-next) opens in your browser.

### WinGet

Not ready yet. AnyOwl has been handed in to Microsoft's list for WinGet and has passed its checks there; a person there still has to let it in. Until then, `winget install limulidae.AnyOwl` does not work. Use the Store, the download or PowerShell above. [How it stands](https://github.com/microsoft/winget-pkgs/pull/521423)

### For a whole company

`msiexec /i AnyOwl-x64.msi ALLUSERS=1 /qn` installs AnyOwl for everyone on a computer and shows no window. It needs an administrator. AnyOwl then starts for each person when they sign in.

## Mac

For macOS 13 or newer, with an Apple chip or an Intel processor. Choose one way:

[![Download: The easiest way](docs/images/download.svg)](https://github.com/limulidae/AnyOwl/releases/latest/download/AnyOwl-Mac.zip) [![Homebrew: If you have it](docs/images/homebrew.svg)](#homebrew) [![Terminal: One line to copy](docs/images/terminal.svg)](#terminal-on-a-mac)

### Download for Mac

1. Press **Download** above, and open the file.
2. Open **Install AnyOwl**, which was in it.
3. The Mac says that the app comes from the internet, and that Apple checked it. Press **Open**.
4. The [AnyOwl page](#what-you-see-next) opens in your browser. Later you find AnyOwl in your applications.

### Homebrew

1. Open **Terminal**: press Command and the space bar, type **Terminal**, and press Enter.
2. Copy this line, paste it there, and press Enter:

```sh
brew install --cask limulidae/anyowl/anyowl
```

Then open AnyOwl from your applications. The [AnyOwl page](#what-you-see-next) opens in your browser.

### Terminal on a Mac

1. Open **Terminal**: press Command and the space bar, type **Terminal**, and press Enter.
2. Copy this line, paste it there, and press Enter:

```sh
curl -fsSL https://raw.githubusercontent.com/limulidae/AnyOwl/main/install.sh | sh
```

After a short time, the [AnyOwl page](#what-you-see-next) opens in your browser.

## Linux

Choose one way:

[![Download: Ubuntu and Debian](docs/images/linux-download.svg)](https://github.com/limulidae/AnyOwl/releases/latest/download/anyowl-linux-amd64.deb) [![Terminal: Any Linux](docs/images/linux-terminal.svg)](#terminal-on-linux) [![RPM: Fedora and kin](docs/images/linux-rpm.svg)](#fedora-red-hat-and-opensuse) [![Homebrew: If you have it](docs/images/linux-homebrew.svg)](#homebrew-on-linux) [![Arch: Its own source](docs/images/linux-arch.svg)](#arch-linux)

### Download for Ubuntu and Debian

For Ubuntu 22.04 and Debian 12, or newer.

1. Press **Download** above, and open the file. The software centre shows AnyOwl.
2. It says "Potentially unsafe", because the file does not come from its own store. Press **Install**, press **Install** once more, and enter your password.
3. Open **AnyOwl** from your apps. The [AnyOwl page](#what-you-see-next) opens in your browser.

If no software centre opens, run `sudo apt install ./anyowl-linux-amd64.deb` in the folder where the file is. From then on, AnyOwl gets its updates together with your system.

Does your computer have an ARM processor? Then [download this file](https://github.com/limulidae/AnyOwl/releases/latest/download/anyowl-linux-arm64.deb) instead.

### Terminal on Linux

1. Open a terminal. On many systems, Ctrl, Alt and T together open one.
2. Copy this line, paste it there, and press Enter:

```sh
curl -fsSL https://raw.githubusercontent.com/limulidae/AnyOwl/main/install.sh | sh
```

After a short time, the [AnyOwl page](#what-you-see-next) opens in your browser. Do not put `sudo` in front of the line: it installs AnyOwl for your own account.

AnyOwl stops when you sign out. To prevent this, for example on a server, run `loginctl enable-linger` once.

### Fedora, Red Hat and openSUSE

Download the package for your processor, [anyowl-linux-x86_64.rpm](https://github.com/limulidae/AnyOwl/releases/latest/download/anyowl-linux-x86_64.rpm) or [anyowl-linux-aarch64.rpm](https://github.com/limulidae/AnyOwl/releases/latest/download/anyowl-linux-aarch64.rpm), and open it. Or in a terminal, in the folder where it lies:

```sh
sudo dnf install ./anyowl-linux-x86_64.rpm
```

On openSUSE, tell the system the key first, then install:

```sh
sudo rpm --import https://github.com/limulidae/AnyOwl/raw/main/pack/linux/rpm/repodata/repomd.xml.key
sudo zypper install ./anyowl-linux-x86_64.rpm
```

From then on, AnyOwl gets its updates together with your system, as it does on Ubuntu and Debian.

### Homebrew on Linux

One line installs AnyOwl, and Homebrew brings the newer versions:

```sh
brew install limulidae/anyowl/anyowl
```

Then open AnyOwl once, with `anyowl`. It runs, starts when you sign in, and its page opens in your browser.

### Arch Linux

AnyOwl keeps a source of its own for Arch Linux. You add the source once, and pacman installs AnyOwl and brings its updates together with your system's own.

First, tell pacman that AnyOwl's key may be trusted. The key signs the package and the list of the source, so pacman takes only what AnyOwl itself gave out:

```sh
curl -fsSL https://github.com/limulidae/AnyOwl/releases/latest/download/anyowl.asc | sudo pacman-key --add -
sudo pacman-key --lsign-key AnyOwl
```

Then add these lines at the end of `/etc/pacman.conf`. Both kinds of processor are there; pacman takes the one that is yours:

```ini
[anyowl-x86_64]
SigLevel = Required DatabaseRequired
Server = https://github.com/limulidae/AnyOwl/releases/latest/download

[anyowl-aarch64]
SigLevel = Required DatabaseRequired
Server = https://github.com/limulidae/AnyOwl/releases/latest/download
```

And install AnyOwl:

```sh
sudo pacman -Sy anyowl
```

Open AnyOwl once, with `anyowl`. It runs, starts when you sign in, and its page opens in your browser. A newer version comes when you update your system, with `sudo pacman -Syu`.

A package for the Arch User Repository is also made. New accounts there are closed for now, after an attack with harmful packages, so it waits until they open again.

## What you see next

The AnyOwl page opens in your browser. It shows the AI that it found on your computer. If it found none, it helps you to add one.

![The AnyOwl page: your AI on the left, your apps on the right, and AnyOwl on your computer between them](docs/images/page.jpg)

AnyOwl starts when you sign in to your computer. [How to use it](docs/use.md)

## Build it yourself

**Windows:** paste this line in PowerShell:

```powershell
irm https://raw.githubusercontent.com/limulidae/AnyOwl/main/build.ps1 | iex
```

**Mac and Linux:** paste this line in a terminal:

```sh
curl -fsSL https://raw.githubusercontent.com/limulidae/AnyOwl/main/build.sh | sh
```

It gets the newest code, builds it, and puts it in the place of your AnyOwl. Your apps and settings stay. What it needs, [Git](https://git-scm.com) and [Go](https://go.dev/dl/), it gets if you do not have it. The same line brings you the newest code again. The code is in the folder `AnyOwl` of your own folder.

## A newer version

AnyOwl looks once a day whether there is a newer version. Then its page says what is new, and you press **Update**. The page shows how far it is, and which version runs in the end.

- **Ubuntu and Debian, Fedora, Red Hat, openSUSE and Arch Linux:** a newer version comes with the updates of the system.
- **Microsoft Store:** Windows brings the newer version by itself.
- **Homebrew:** `brew upgrade anyowl` in a terminal also works. On Linux, `anyowl restart` after it.
- **AnyOwl 0.1.1 and older** do not look by themselves. Install the newer version over them in the same way.

Your apps stay connected, and your settings stay as they are.

## Remove AnyOwl

On its page, open **Settings**, **Advanced**, and press **Remove AnyOwl**. Or remove it like any other program:

- **Windows:** in **Settings**, **Apps**.
- **Mac:** move AnyOwl from Applications to the Bin. With Homebrew, `brew uninstall --cask anyowl`.
- **Ubuntu and Debian:** `sudo apt remove anyowl`.
- **Arch Linux:** `sudo pacman -R anyowl`.
- **Linux with Homebrew:** `brew uninstall --formula anyowl`.
- **In a terminal:** `anyowl uninstall`. On a Mac, if you installed it with the one line: `~/.local/bin/anyowl uninstall`. With `--all` it also deletes everything that AnyOwl stored.
