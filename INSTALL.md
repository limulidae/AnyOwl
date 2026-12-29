# Install AnyOwl

| | Ways to install it | Coming later |
| --- | --- | --- |
| **Windows** 10 and 11 | open a file, or one line in PowerShell | Microsoft Store, WinGet |
| **Mac** with macOS 12 or newer | open a file, one line in a terminal, or Homebrew | |
| **Ubuntu, Debian** | open a file; updates come with your system | |
| **Any Linux** | one line in a terminal | |

Each way works on Intel, AMD and ARM processors, and on Macs with an Apple chip. Only on Ubuntu and Debian, and for everyone on a Windows computer, do you need an administrator. Nothing else has to be installed. AnyOwl goes into your own folder, starts when you sign in, and opens its page in your browser.

## Windows

**Open a file**

1. Download [AnyOwl-x64.msi](https://github.com/limulidae/AnyOwl/releases/latest/download/AnyOwl-x64.msi). For an ARM processor, take [AnyOwl-arm64.msi](https://github.com/limulidae/AnyOwl/releases/latest/download/AnyOwl-arm64.msi).
2. Open it. No company has signed this file yet, so Windows may say "Windows protected your PC". Press **More info**, then **Run anyway**.
3. Press **Only for me**. The other button installs AnyOwl for everyone on this computer, and needs an administrator.

**One line in PowerShell**

```powershell
irm https://raw.githubusercontent.com/limulidae/AnyOwl/main/install.ps1 | iex
```

It installs the same file, only for you.

**For a whole company**

`msiexec /i AnyOwl-x64.msi ALLUSERS=1 /qn` installs AnyOwl for everyone on a computer and shows no window. AnyOwl then starts for each person when they sign in.

## Mac

**Open a file**

1. Download [AnyOwl-Mac.zip](https://github.com/limulidae/AnyOwl/releases/latest/download/AnyOwl-Mac.zip) and open **Install AnyOwl** in it.
2. The Mac says that the app comes from the internet, and that Apple checked it. Press **Open**.

**One line in a terminal**

```sh
curl -fsSL https://raw.githubusercontent.com/limulidae/AnyOwl/main/install.sh | sh
```

**With Homebrew**

```sh
brew install limulidae/anyowl/anyowl
```

## Linux

**Open a file** (Ubuntu 22.04 and Debian 12, or newer)

1. Download [anyowl-linux-amd64.deb](https://github.com/limulidae/AnyOwl/releases/latest/download/anyowl-linux-amd64.deb). For an ARM processor, take [anyowl-linux-arm64.deb](https://github.com/limulidae/AnyOwl/releases/latest/download/anyowl-linux-arm64.deb).
2. Open it with your software centre, or run `sudo apt install ./anyowl-linux-amd64.deb` in the folder where it is.
3. Open **AnyOwl** from your apps, or run `anyowl`.

From then on, AnyOwl gets its updates together with your system.

**One line in a terminal** (any Linux)

```sh
curl -fsSL https://raw.githubusercontent.com/limulidae/AnyOwl/main/install.sh | sh
```

AnyOwl stops when you sign out. To prevent this, for example on a server, run `loginctl enable-linger` once.

## Build it yourself

You need [Git](https://git-scm.com) and [Go](https://go.dev/dl/) 1.24 or newer.

**Windows** (PowerShell)

```powershell
git clone https://github.com/limulidae/AnyOwl
cd AnyOwl
go build -o anyowl.exe .
go build -ldflags "-H windowsgui" -o anyowlw.exe .
.\anyowl.exe install; .\anyowl.exe open
```

**Mac and Linux**

```sh
git clone https://github.com/limulidae/AnyOwl
cd AnyOwl
go build -o anyowl .
./anyowl install && ./anyowl open
```

## A newer version

Install it again in the same way. On Ubuntu and Debian it comes with the updates of the system, and with Homebrew by `brew upgrade anyowl`. Your apps stay connected, and your settings stay as they are.

## Remove AnyOwl

On its page, open **Settings**, **Advanced**, and press **Remove AnyOwl**. Or remove it like any other program:

- **Windows:** in **Settings**, **Apps**.
- **Mac:** move AnyOwl from Applications to the Bin. With Homebrew, `brew uninstall anyowl`.
- **Ubuntu and Debian:** `sudo apt remove anyowl`.
- **In a terminal:** `anyowl uninstall`. With `--all` it also deletes everything that AnyOwl stored.
