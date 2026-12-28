# Use AnyOwl

AnyOwl lends your AI to the apps you choose. It runs in the background. It has one page in your browser, and you decide everything there.

## Install

<!-- tabs -->
```powershell Windows
irm https://raw.githubusercontent.com/limulidae/AnyOwl/main/install.ps1 | iex
```
```sh Mac and Linux
curl -fsSL https://raw.githubusercontent.com/limulidae/AnyOwl/main/install.sh | sh
```
<!-- /tabs -->

> There is no release yet, so these commands do not work today. With Go 1.24 you can build AnyOwl yourself: `git clone https://github.com/limulidae/AnyOwl && cd AnyOwl && go build -o anyowl . && ./anyowl install`

You do not need administrator rights. The installer puts one program into your own folder. The program starts when you sign in. At the end, the installer opens the AnyOwl page. To get a newer version later, run the same command again. Your apps stay connected.

## Set up an AI

Run `anyowl` to open the page, and go to **AI**.

- **A plan you pay for.** If Claude Code or Codex is on your computer, AnyOwl finds it. If it is missing, the page shows the company's own install command and runs it in a window that you can watch. You sign in there. AnyOwl never sees your sign-in.
- **An open model.** Start Ollama, LM Studio, llama.cpp, vLLM or another program for open models. AnyOwl finds it.
- **An API key.** Choose the company and paste your key. The key stays on this computer, and AnyOwl sends it only to that company.

**Test: say hello** sends one short question to the AI, to test the complete connection.

## Connect an app

- **A website:** press the AnyOwl button on the website. The AnyOwl page shows a code with four characters. The website must show the same code.
- **A program:** start the program. Its request appears on the AnyOwl page.
- **A program that needs an OpenAI address and key:** press **Connect an app** and enter a name for the program. Then copy the address and the key into its settings.

The AnyOwl page shows what you allow. To change it at any time, click the app in the list. You set the limits, and an app cannot change them.

## What AnyOwl stores

AnyOwl stores its data in one folder, `.anyowl`, in your home folder. Each program that you connect stores its own token, usually in `~/.config/<name of the program>/`. `anyowl uninstall --all` does not delete these files, but the tokens in them no longer work. Claude Code, Codex and similar programs may keep their own records, as they do when you use them yourself. The history of questions stays on your computer for 14 days. You can delete it. You can also choose that AnyOwl does not keep the text.

AnyOwl does not tell anyone how you use it. It connects to the websites you connected and to the AI companies you set up. Once a day it also checks for newer adapters. You can turn this check off.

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
anyowl demo                  run a small chat website to try AnyOwl
anyowl page                  print an address that opens the page in another browser
anyowl check-site SITE CODE  for developers: test the AnyOwl connection of a website
anyowl start | restart | stop
anyowl install               start AnyOwl when you sign in
anyowl uninstall             remove AnyOwl (--all also deletes everything it stored)
anyowl version
```
