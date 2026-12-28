<img src="internal/web/page/icon.svg" width="56" alt="">

# AnyOwl

**Use your own AI in any app:** your Claude or ChatGPT plan, an API key, or a free AI on your computer.

![The AnyOwl page: your AI on the left, your apps on the right, and AnyOwl on your computer between them](docs/images/page.jpg)

## Install

- **Windows:** open [AnyOwl-Setup.exe](https://github.com/limulidae/AnyOwl/releases/latest/download/AnyOwl-Setup.exe)
- **Mac:** open [AnyOwl-Mac.zip](https://github.com/limulidae/AnyOwl/releases/latest/download/AnyOwl-Mac.zip)
- **Linux:** `curl -fsSL https://raw.githubusercontent.com/limulidae/AnyOwl/main/install.sh | sh`

There is no release yet, so these do not work today. [Build it yourself](docs/use.md#install)

## Connect your app

```js
const ai = await anyowl.connect({ app: 'Notes' })
console.log(await ai.ask('Say hello in Finnish'))
```

[A program](docs/program.md) · [A website](docs/website.md) · [Any language](examples) · [Your coding agent does it](docs/agents.md)

Before you open a public website, read [what each AI company allows](docs/ways.md).

---

[Help](docs/use.md) · [How it works](docs/index.md) · [What it protects](docs/safety.md) · [Contributing](CONTRIBUTING.md) · [Security](SECURITY.md) · [MIT](LICENSE)
