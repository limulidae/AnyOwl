# Use AnyOwl

AnyOwl lends your AI to the apps you choose. It runs in the background and has one page in your browser, where you decide everything.

## Install

<!-- tabs -->
```powershell Windows
irm https://raw.githubusercontent.com/limulidae/AnyOwl/main/install.ps1 | iex
```
```sh Mac and Linux
curl -fsSL https://raw.githubusercontent.com/limulidae/AnyOwl/main/install.sh | sh
```
<!-- /tabs -->

> There is no release yet, so these lines find nothing today. With Go 1.24 you can build it: `git clone https://github.com/limulidae/AnyOwl && cd AnyOwl && go build -o anyowl . && ./anyowl install`

It asks for no administrator. It puts one program into your own folder, has it start when you sign in, and opens its page. The same line brings a newer version later; what you linked stays.

## Set up an AI

Open the page (`anyowl`) and go to **AI**.

- **A plan you pay for.** Claude Code or Codex that is on your computer is found by itself. When it is missing, the page shows the company's own install command and runs it in a window you can watch. You sign in there; AnyOwl never sees it.
- **An open model.** Start Ollama, LM Studio, llama.cpp, vLLM or another; it is found.
- **An API key.** Pick the company and paste your key. It stays on this computer and is sent to that company alone.

**Test it: say hello** asks one short question the whole way.

## Link an app

- **A website:** press its AnyOwl button. Your page shows a card with four letters; the site must show the same.
- **A program:** start it. It asks by itself.
- **A program that wants an OpenAI address and key:** Link an app, give it a name, paste the two into its settings.

What you allow is on the card, and you can change it any time by pressing the app's row. Limits you set are yours: an app cannot ask them away.

## What it keeps

What AnyOwl keeps is in one folder, `.anyowl`, in your own. Each program you linked keeps its own token, and Claude Code, Codex and the like may keep records of their own, as they do when you use them yourself. The history of what was asked stays 14 days on your computer. You can clear it, or have it keep no words at all.

It tells nobody how you use it. It calls the sites you linked, the AI companies you set up, and once a day looks for newer adapters if you leave that on.

## On a server without a screen

```sh
anyowl page
# http://127.0.0.1:7717/#ticket=…
```

From your own computer, first open a way there, then the address it printed:

```sh
ssh -L 7717:127.0.0.1:7717 you@server
```

On Linux it stops when you sign out, unless you once run `loginctl enable-linger`.

## Two computers

Link both to the same account at a site. The one that connected last and is ready answers; when it goes, the other takes the next question.

## Commands

```
anyowl                    open the page
anyowl status             what runs, what is linked
anyowl check claude       try an AI with three short questions
anyowl link SITE CODE     link a site by hand
anyowl demo               a small chat site to try it with
anyowl stop | start | restart
anyowl uninstall          take it out (--all: what you linked, too)
```
