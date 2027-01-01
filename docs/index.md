# Let your app use the AI that people already have

People pay for Claude, ChatGPT and other AIs, or run open models at home. With AnyOwl, these AIs can answer your app. You do not pay for the AI, and you do not store any keys. Each person uses their own AI, and your app gets only the answers.

```js
const ai = await anyowl.connect({ app: 'Notes' })
console.log(await ai.ask('Say hello in Finnish'))
```

<!-- cards -->
[I'm building a website](website.md)
Your server offers one WebSocket address. The person's computer connects to it.

[I'm building a program](program.md)
It runs on the person's own computer: a desktop app, a command line tool, a script or a local server.

[I'm building an app for the phone](phone.md)
It runs on the person's phone, and the AI on their computer at home answers it, from any network.

[I use a coding agent](agents.md)
Paste one prompt. The agent connects your app for you.

[I just want to use AnyOwl](use.md)
Install it, connect an app, and decide what each app may do.
<!-- /cards -->

## How it works

![AnyOwl on the person’s computer opens a WebSocket to your website. Your program asks AnyOwl over HTTP. AnyOwl asks Claude Code or Codex, an official API, or an open model.](images/whole.svg)

AnyOwl is a small program on the person's computer. It runs the AI companies' own programs, unchanged, with the sign-in that the person made there. It never reads that sign-in, and it never pretends to be one of those programs. Your app asks in the same way, whichever AI answers.

## What your app can do

Your code is the same for every AI. You can stream an answer, stop it, continue a conversation, get JSON that follows a schema, send images, and work in a folder with the AI's full set of tools.

- **You can use any language.** A program uses plain HTTP and JSON. A website uses a WebSocket on your own server. There are packages for JavaScript and Python, and [complete examples](https://github.com/limulidae/anyowl-sample-apps) in PHP, C#, Java and Go that need no package.
- **A program that already uses the OpenAI format** needs only an address and a key.
- **The [protocol](../spec/README.md) is fully documented** and has test conversations. You can build either side without our code.

## What the person decides

- **Whether your app is connected.** AnyOwl asks them once. They can disconnect your app at any time.
- **What your app may do.** Every tool the AI has is available to your app by default: web search, files, commands and the tools the person connected to their AI. What it can do depends on the AI itself.
- **How much your app may use.** They can limit the questions per day, the tokens per day, or how much of their plan is used, so that the rest stays for them.
- **Which AI answers your app.**

## Before you begin

- The answer comes from the person's computer. If it is off, there is no answer, and your app gets a clear error.
- No question and no answer goes through a server of ours. A website needs a server that can keep a WebSocket open. [What this means for your hosting](website.md#where-your-site-runs)
- Companies have rules about their plans. Some do not want public websites to use the plans of their customers. AnyOwl shows each rule to the person. The [table of supported AIs](ways.md) shows what each company writes. If people other than you and your friends will use your app, read it first, and ask the company.
- [What AnyOwl protects, and what it cannot protect](safety.md)
- [What AnyOwl keeps, and what leaves the computer](privacy.md)
