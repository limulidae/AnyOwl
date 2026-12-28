<img src="internal/web/page/icon.svg" width="56" alt="">

# AnyOwl

**Lend your AI, nothing else.**

AnyOwl lets any app or website use the AI that a person already has: their Claude or ChatGPT plan, their API keys, or the open models on their computer. It is one small program that runs in the background. It has a page in the browser. On this page, the person decides which app may use what.

[Documentation](docs/index.md) · [Install](#install) · [Connect your app](#connect-your-app)

![The AnyOwl page: every app, what it may use, and what it asked today](docs/images/page.jpg)

## For the person

- **Your AI answers, on your computer.** AnyOwl runs Claude Code and Codex unchanged, with the sign-in you made in them. AnyOwl never reads that sign-in.
- **An app gets text only.** You can also allow web search, a folder or commands, separately for each app. A website can never use a folder or run a command.
- **You set the limits.** You can limit the questions per day, the tokens per day, or how much of your plan is used, so that the rest stays for you.
- **You see everything.** The history shows each question, what the AI did and how much it used. One button stops a question. One button disconnects an app.

## For the developer

```js
import anyowl from 'anyowl'

const ai = await anyowl.connect({ app: 'Notes' })
console.log(await ai.ask('Say hello in Finnish'))
```

(The package is not on npm yet. Until then, clone this repository and run `npm install /path/to/AnyOwl/clients/js` in your project.)

You do not pay for the AI, and you do not store any keys. Your code is the same for every AI. You can stream an answer, stop it, continue a conversation, get JSON that follows a schema, send images, and work in a folder if the person allowed it.

- You can use any language. A program uses plain HTTP and JSON. A website uses a WebSocket on your own server. There are packages for JavaScript and Python. There are also [complete examples](examples) in PHP, C#, Java and Go that need no package.
- A program that already uses the OpenAI format needs only an address and a key.
- The [protocol](spec/README.md) is fully documented and has test conversations. You can build either side without this code.

## Install

> There is no release yet. For now, use Go 1.24 and run: `git clone https://github.com/limulidae/AnyOwl && cd AnyOwl && go build -o anyowl . && ./anyowl install`. The program stays in that folder: type `./anyowl` there, or add the folder to your `PATH`. The commands below will work when there is a release.

```powershell
irm https://raw.githubusercontent.com/limulidae/AnyOwl/main/install.ps1 | iex    # Windows
```
```sh
curl -fsSL https://raw.githubusercontent.com/limulidae/AnyOwl/main/install.sh | sh    # Mac and Linux
```

AnyOwl is one file of about 13 MB. You do not need administrator rights, and you do not need to install anything else. To remove it, run `anyowl uninstall`. [More](docs/use.md)

## Connect your app

- [Connect a website in five minutes](docs/website.md)
- [Connect a program in five minutes](docs/program.md)
- [Let your coding agent do it](docs/agents.md)

To try AnyOwl before you write code, press **Try the small chat** on its page. It is a small website that comes with AnyOwl, and you connect it with one click.

## Supported AIs

| | |
| --- | --- |
| Plans, through the company's own program | Claude Code, Codex, OpenCode |
| Open models on the computer | Ollama, LM Studio, llama.cpp, vLLM and more |
| API keys | Claude, OpenAI, Gemini, Mistral, DeepSeek, Grok, OpenRouter and more, or any address that uses the OpenAI format |

AnyOwl uses only official ways: what a company offers and documents for use from other programs. If a company's rules forbid this, AnyOwl has no adapter for it. The [table of supported AIs](docs/ways.md) shows what the rules of each company say, and whether we have tested that AI. We have not tested most of the API keys yet.

**Read the rules before you open a public website.** You may run a company's own program with your own plan on your own computer. But Anthropic does not allow developers to route requests through their users' plans, and OpenAI recommends API keys for automation. If people other than you and your friends will use your app, ask the company first.

Each AI is described in one JSON file, so you can [add an AI](adapters/README.md) without changing any code.

## What to know

- The person's computer must be on. If it is off, there is no answer, and your app gets a clear error.
- There is no server and no relay in between. A website needs a server that can keep a WebSocket open.
- AnyOwl is new. We tested it with the companies' real programs on Windows, Mac and Linux, but with a simulated AI. It has not yet run for a long time with real accounts. [What AnyOwl protects, and what it cannot protect](docs/safety.md)

[Contributing](CONTRIBUTING.md) · [Report a security problem](SECURITY.md) · [MIT](LICENSE)
