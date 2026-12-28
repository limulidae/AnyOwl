<img src="internal/web/page/icon.svg" width="56" alt="">

# AnyOwl

**Lend the AI, nothing else.**

AnyOwl lets any app or website be answered by the AI a person already has: the Claude or ChatGPT plan they pay for, their API keys, or the open models on their computer. It is one small program in the background, with a page in the browser where the person decides who may use what.

[繁體中文](README.zh-TW.md) · [Documentation](docs/en/index.md) · [Install](#install) · [Connect your app](#connect-your-app)

![The page: every app with what it may use, and what it asked today](docs/images/page.jpg)

## For the person

- **Your AI answers, on your computer.** Claude Code and Codex run unchanged, with the sign-in you made in them. AnyOwl never reads that sign-in.
- **An app gets words.** Web search, a folder or commands are yours to add, app by app. A website can never have a folder or a command.
- **You set how far.** So many questions a day, so many tokens, or a share of your plan that is kept for yourself.
- **You see everything.** Each question, what it did and what it used. One press stops it, one press disconnects the app.

## For the developer

```js
import anyowl from 'anyowl'

const ai = await anyowl.connect({ app: 'Notes' })
console.log(await ai.ask('Say hello in Finnish'))
```

(Not on npm yet: until then, `npm install ./clients/js` out of this repository.)

You pay for no AI and keep no keys. The same way of asking works whichever AI answers, with streaming, stopping, talks that go on, JSON by a schema, pictures, and work in a folder where the person allowed it.

- Any language: underneath it is plain HTTP and JSON, or a WebSocket at your own server for websites. There are packages for JavaScript and Python, and [whole examples](examples) in PHP, C#, Java and Go that need none.
- Programs that already speak OpenAI's format only need an address and a key.
- The [protocol](spec/README.md) is written down in full, with test conversations, so either side can be built without this code.

## Install

> There is no release yet, so for now: `git clone https://github.com/limulidae/AnyOwl && cd AnyOwl && go build -o anyowl . && ./anyowl install` (Go 1.24). The lines below are for when there is one.

```powershell
irm https://raw.githubusercontent.com/limulidae/AnyOwl/main/install.ps1 | iex    # Windows
```
```sh
curl -fsSL https://raw.githubusercontent.com/limulidae/AnyOwl/main/install.sh | sh    # Mac and Linux
```

One file of about 10 MB, no administrator, nothing else to install. `anyowl uninstall` takes it out again. [More](docs/en/use.md)

## Connect your app

- [A website in five minutes](docs/en/website.md)
- [A program in five minutes](docs/en/program.md)
- [Let your coding agent do it](docs/en/agents.md)

To see it first: `anyowl demo` opens a small chat website that is linked with a few clicks.

## Which AIs

| | |
| --- | --- |
| Plans, through the company's own program | Claude Code, Codex, OpenCode |
| Open models on the computer | Ollama, LM Studio, llama.cpp, vLLM and more |
| API keys | Claude, OpenAI, Gemini, Mistral, DeepSeek, Grok, OpenRouter and more, or any address that speaks OpenAI's format |

Only by the front door: what a company offers and documents for use from other programs. Where a company's rules forbid it, there is no adapter. [The table of every way in](docs/en/ways.md) comes with what each company's rules say and whether it was tried yet; most of the API keys were not.

**Read the rules before you open a public site.** You may run a company's own program with your own plan on your own computer. But Anthropic does not let developers route requests through their users' plans, and OpenAI recommends API keys for automation. Beyond yourself and your friends, ask the company first.

An AI is one JSON file, so [adding one](adapters/README.md) touches no code.

## What to know

- The computer has to be on. When it is off there is no answer, and the app is told so plainly.
- There is no server in between, and no relay. A website needs a server that can hold a WebSocket open.
- It is young. The companies' real programs were tested on Windows, Mac and Linux against a stand-in for the companies themselves; it has not yet run for long with real accounts. [What it guards and what it cannot](docs/en/safety.md)

[Contributing](CONTRIBUTING.md) · [Reporting a hole](SECURITY.md) · [MIT](LICENSE)
