# Use AnyOwl

Do you pay for Claude or ChatGPT? With AnyOwl, your other apps can use that AI too. You do not pay twice, and the apps never see your sign-in. No plan? A key from an AI company works too, or a free AI that runs on your own computer.

AnyOwl runs in the background. It has one page in your browser, and you decide everything there:

- **An app gets only the answers.** It sees none of your files, unless you allow a folder. A website can never have one.
- **You set the limits:** how many questions a day, and how much of your plan.
- **You see what was asked,** and you can pause or remove an app at any time.

## Install

- **Windows:** download [AnyOwl-Setup.exe](https://github.com/limulidae/AnyOwl/releases/latest/download/AnyOwl-Setup.exe) and open it.
- **Mac:** download [AnyOwl-Mac.zip](https://github.com/limulidae/AnyOwl/releases/latest/download/AnyOwl-Mac.zip) and open **Install AnyOwl** in it.
- **Linux:** run this in a terminal: `curl -fsSL https://raw.githubusercontent.com/limulidae/AnyOwl/main/install.sh | sh`

> There is no release yet, so these files cannot be downloaded today. With Go 1.24 you can build AnyOwl yourself: `git clone https://github.com/limulidae/AnyOwl && cd AnyOwl && go build -o anyowl . && ./anyowl install`

**Your computer may warn you.** No company has signed these files yet, so Windows and the Mac do not know who made them.

- **Windows** says "Windows protected your PC". Press **More info**, then **Run anyway**.
- **A Mac** says that it could not check the app. Press **Done**. Then open **System Settings**, **Privacy & Security**, and press **Open Anyway**.

You do not need administrator rights, and nothing else has to be installed. AnyOwl goes into your own folder, starts when you sign in, and opens its page in your browser.

**A newer version:** download and open the file again. Your apps stay connected.

**Remove AnyOwl:** on its page, open **Settings**, **Advanced**, and press **Remove AnyOwl**. Or remove it like any other program: on Windows in **Settings**, **Apps**, on a Mac by moving AnyOwl from Applications to the Bin.

**In a terminal** you can also install it with one line:

<!-- tabs -->
```powershell Windows
irm https://raw.githubusercontent.com/limulidae/AnyOwl/main/install.ps1 | iex
```
```sh Mac and Linux
curl -fsSL https://raw.githubusercontent.com/limulidae/AnyOwl/main/install.sh | sh
```
<!-- /tabs -->

## Add your AI

AnyOwl looks for the AI on your computer and shows it on its page. If nothing is there, the page asks what you have:

- **A plan you pay for,** for example Claude or ChatGPT. Press **Install**. AnyOwl installs the company's own program and then asks you to sign in. The sign-in opens in your browser. AnyOwl never sees it.
- **A free AI on your computer.** Install Ollama or LM Studio and download a model in it. AnyOwl finds it by itself.
- **An API key.** Choose the company and paste your key. The key stays on this computer, and AnyOwl sends it only to that company.

Press **Test** to see that it answers. If the AI needs an update, press **Update**.

## Add an app

To see it work first, press **Try Small talk**. It is a small chat that comes with AnyOwl.

- **A website or a program:** press its AnyOwl button. Its request appears on the AnyOwl page. If the page shows a code with four characters, the app must show the same code. Then press **Allow**.
- **A program that asks for an OpenAI address and key:** press **Add an app**, then **Other ways**. Copy the address and the key into the program.

The page says in a few sentences what the app can do. Press **Change** to give it less, or more. Click an app at any time to change this, to pause it, or to remove it.

## What AnyOwl stores

AnyOwl stores its data in one folder, `.anyowl`, in your home folder. Each program that you connect stores its own token, usually in `~/.config/<name of the program>/`. `anyowl uninstall --all` does not delete these files, but the tokens in them no longer work. Claude Code, Codex and similar programs may keep their own records, as they do when you use them yourself. The history of questions stays on your computer for 14 days. You can delete it. You can also choose that AnyOwl does not keep the text.

AnyOwl does not tell anyone how you use it. It connects to the websites you connected and to the AI companies you set up. Once a day it also checks whether it can support newer versions of the AIs. You can turn this check off in **Settings**.

## On a server without a screen

```sh
anyowl page
# http://127.0.0.1:7717/#ticket=…
```

On your own computer, run this command. Then open the address that `anyowl page` printed. The address works once, for five minutes.

```sh
ssh -L 7717:127.0.0.1:7717 you@server
```

On Linux, AnyOwl stops when you sign out. To prevent this, run `loginctl enable-linger` once.

## Two computers

Connect both computers to the same account on a website. The computer that connected last and is ready answers. If it disconnects, the other computer answers the next question.

## Commands

```
anyowl                       open the page (and start AnyOwl if it is not running)
anyowl status                show if AnyOwl runs, your AIs and your apps
anyowl check claude          test an AI with three short questions
anyowl link SITE CODE        connect a website with the code it shows
anyowl demo                  open Small talk, a small chat to try AnyOwl
anyowl page                  print an address that opens the page in another browser
anyowl check-site SITE CODE  for developers: test the AnyOwl connection of a website
anyowl start | restart | stop
anyowl install               start AnyOwl when you sign in
anyowl uninstall             remove AnyOwl (--all also deletes everything it stored)
anyowl version
```
