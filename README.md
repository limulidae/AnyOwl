<img src="internal/web/page/icon.svg" width="56" alt="">

# AnyOwl

**Use your own AI in any app.**

Do you pay for Claude or ChatGPT? With AnyOwl, your other apps can use that AI too. You do not pay twice, and the apps never see your sign-in.

![The AnyOwl page: your AI on the left, your apps on the right, and AnyOwl on your computer between them](docs/images/page.jpg)

1. **Install AnyOwl** on your computer. It opens its page in your browser.
2. **Add your AI.** AnyOwl finds what you have. If something is missing, press the button and AnyOwl installs it.
3. **Press the AnyOwl button** in an app or on a website, and press **Allow**.

- **An app gets only the answers.** It sees none of your files, unless you allow a folder. A website can never have one.
- **You set the limits:** how many questions a day, and how much of your plan.
- **You see what was asked,** and you can pause or remove an app at any time.

No plan? A key from an AI company works too, or a free AI that runs on your own computer.

[Install](#install) · [Help](docs/use.md) · [Connect your app](#connect-your-app) (for developers)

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

> There is no release yet, so these files cannot be downloaded today. With Go 1.24 you can build AnyOwl yourself: `git clone https://github.com/limulidae/AnyOwl && cd AnyOwl && go build -o anyowl . && ./anyowl install`

- **Windows:** download [AnyOwl-Setup.exe](https://github.com/limulidae/AnyOwl/releases/latest/download/AnyOwl-Setup.exe) and open it.
- **Mac:** download [AnyOwl-Mac.zip](https://github.com/limulidae/AnyOwl/releases/latest/download/AnyOwl-Mac.zip) and open **Install AnyOwl** in it.
- **Linux:** run this in a terminal: `curl -fsSL https://raw.githubusercontent.com/limulidae/AnyOwl/main/install.sh | sh`

AnyOwl opens its page in your browser. You do not need administrator rights, and nothing else has to be installed. [If Windows or the Mac warns you, updates, and how to remove AnyOwl](docs/use.md)

## Connect your app

- [Connect a website in five minutes](docs/website.md)
- [Connect a program in five minutes](docs/program.md)
- [Let your coding agent do it](docs/agents.md)

To try AnyOwl before you write code, press **Try Small talk** on its page. It is a small website that comes with AnyOwl, and you connect it with one click.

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
