# Install AnyOwl

> The first version is not out yet, so the ways marked "with the first version" do not work today. Until then, [build it yourself](#build-it-yourself).

| | With the first version | Coming later |
| --- | --- | --- |
| **Windows** 10 and 11 | open a file, or one line in a terminal | Microsoft Store, WinGet |
| **Mac** with macOS 12 or newer | open a file, or one line in a terminal | Homebrew |
| **Linux** | one line in a terminal | APT |

Each way works on Intel, AMD and ARM processors, and on Macs with an Apple chip. You do not need administrator rights, and nothing else has to be installed. AnyOwl goes into your own folder, starts when you sign in, and opens its page in your browser.

## Windows

**Open a file**

1. Download [AnyOwl-Setup.exe](https://github.com/limulidae/AnyOwl/releases/latest/download/AnyOwl-Setup.exe). For an ARM processor, take [AnyOwl-Setup-arm64.exe](https://github.com/limulidae/AnyOwl/releases/latest/download/AnyOwl-Setup-arm64.exe).
2. Open it. No company has signed this file yet, so Windows may say "Windows protected your PC". Press **More info**, then **Run anyway**.

**One line in a terminal** (PowerShell)

```powershell
irm https://raw.githubusercontent.com/limulidae/AnyOwl/main/install.ps1 | iex
```

## Mac

**Open a file**

1. Download [AnyOwl-Mac.zip](https://github.com/limulidae/AnyOwl/releases/latest/download/AnyOwl-Mac.zip) and open **Install AnyOwl** in it.
2. No company has signed this file yet, so the Mac says that it could not check the app. Press **Done**. Then open **System Settings**, **Privacy & Security**, and press **Open Anyway**.

**One line in a terminal**

```sh
curl -fsSL https://raw.githubusercontent.com/limulidae/AnyOwl/main/install.sh | sh
```

## Linux

**One line in a terminal**

```sh
curl -fsSL https://raw.githubusercontent.com/limulidae/AnyOwl/main/install.sh | sh
```

AnyOwl stops when you sign out. To prevent this, for example on a server, run `loginctl enable-linger` once.

## Build it yourself

This works today. You need [Git](https://git-scm.com) and [Go](https://go.dev/dl/) 1.24 or newer.

<!-- tabs -->
```powershell Windows
git clone https://github.com/limulidae/AnyOwl
cd AnyOwl
go build -ldflags "-H windowsgui -X github.com/limulidae/AnyOwl/internal/boot.Windowless=yes" -o AnyOwl-Setup.exe .
.\AnyOwl-Setup.exe
```
```sh Mac and Linux
git clone https://github.com/limulidae/AnyOwl
cd AnyOwl
go build -o anyowl .
./anyowl install && ./anyowl open
```
<!-- /tabs -->

## A newer version

Install it again in the same way. Your apps stay connected, and your settings stay as they are.

## Remove AnyOwl

On its page, open **Settings**, **Advanced**, and press **Remove AnyOwl**. Or remove it like any other program:

- **Windows:** in **Settings**, **Apps**.
- **Mac:** move AnyOwl from Applications to the Bin.
- **In a terminal:** `anyowl uninstall`. With `--all` it also deletes everything that AnyOwl stored.
