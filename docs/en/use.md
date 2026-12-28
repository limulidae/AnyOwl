# Use ai-porter

ai-porter lends your AI to the apps you choose. It runs in the background and has one page in your browser, where you decide everything.

## Install

<!-- tabs -->
```powershell Windows
irm https://raw.githubusercontent.com/limulidae/ai-porter/main/install.ps1 | iex
```
```sh Mac and Linux
curl -fsSL https://raw.githubusercontent.com/limulidae/ai-porter/main/install.sh | sh
```
<!-- /tabs -->

> There is no release yet, so these lines find nothing today. With Go 1.24 you can build it: `git clone https://github.com/limulidae/ai-porter && cd ai-porter && go build . && ./ai-porter install`

It asks for no administrator. It puts one program into your own folder, has it start when you sign in, and opens its page. The same line brings a newer version later; what you linked stays.

## Set up an AI

Open the page (`ai-porter`) and go to **AI**.

- **A plan you pay for.** Claude Code or Codex that is on your computer is found by itself. When it is missing, the page shows the company's own install command and runs it in a window you can watch. You sign in there; ai-porter never sees it.
- **An open model.** Start Ollama, LM Studio, llama.cpp, vLLM or another; it is found.
- **An API key.** Pick the company and paste your key. It stays on this computer and is sent to that company alone.

**Test it: say hello** asks one short question the whole way.

## Link an app

- **A website:** press its ai-porter button. Your page shows a card with four letters; the site must show the same.
- **A program:** start it. It asks by itself.
- **A program that wants an OpenAI address and key:** Link an app, give it a name, paste the two into its settings.

What you allow is on the card, and you can change it any time by pressing the app's row. Limits you set are yours: an app cannot ask them away.

## What it keeps

Everything is in one folder, `.ai-porter`, in your own. The history of what was asked stays 14 days on your computer. You can clear it, or have it keep no words at all.

It tells nobody how you use it. It calls the sites you linked, the AI companies you set up, and once a day looks for newer adapters if you leave that on.

## On a server without a screen

```sh
ai-porter page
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
ai-porter                    open the page
ai-porter status             what runs, what is linked
ai-porter check claude       try an AI with three short questions
ai-porter link SITE CODE     link a site by hand
ai-porter demo               a small chat site to try it with
ai-porter stop | start | restart
ai-porter uninstall          take it out (--all: what you linked, too)
```
