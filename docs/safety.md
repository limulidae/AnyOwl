# What AnyOwl protects, and what it does not

AnyOwl makes one promise: an app never sees your sign-in, and only an app you connected can ask your AI. What that AI then does is not held back: **every tool is available by default.**

## How AnyOwl keeps this promise

- **All tools are on, for every app.** Web search, reading and writing files, running commands, and the tools you connected to your AI (such as MCP servers, skills and plugins) are all available, without asking you first. A program such as Claude Code, Codex, Antigravity, Grok Build, GitHub Copilot or OpenCode works in the folder the app names, or in your home folder when it names none, with its own full set of tools — as it does when you use it yourself, with your settings. What an app can do therefore depends on the AI itself: an AI that is only an address (an API key, or a free AI on your computer) has no tools of its own and only writes, and searches where its company offers search.
- **Only apps you connected can ask.** You let each app in once, on the AnyOwl page, and it gets a key of its own. A website or a phone is let in the same way, with a code that works once and your **Allow** on the computer. If you remove an app, or pause it, its key works no more. No port of your computer is open to the internet, and phone and computer talk directly and encrypted.
- **You choose the AI, and how much.** Which AI answers an app is your choice; an app may choose for each question only if you let it, and an AI that costs money for each question only if you allowed it for that app by name. You can limit how many questions an app asks a day, how many tokens, and how much of your plan it may use.
- **Your sign-in stays where it is.** AnyOwl runs the company's program and never reads its tokens. API keys are in a file that only you can read. AnyOwl sends a key only to the company it belongs to.
- **The AnyOwl page is only for you.** It answers only this computer, and no website can use it. You must give each browser access with the `anyowl` command.
- **AnyOwl never updates itself without you.** Once a day it reads two small files on GitHub: one says which AnyOwl is the newest, and the other says how newer versions of the AIs work. It asks for the same two addresses on every computer, and sends only its own version. Both files are signed, and AnyOwl ignores them if the signature is wrong. A newer AnyOwl is downloaded only when you press **Update**. AnyOwl opens it only if it is exactly the file that the signed note names. To switch the daily look off: **Settings**, **Look for new versions by itself**.
- **Stop really stops.** AnyOwl ends the program and everything that the program started. Only then does it say that the question is stopped.

## What you should know

- **Connect only apps you trust.** Because every tool is available, a question from an app can make your AI read and change files, run commands, search the web and use the tools you connected to it — everything you could do yourself. That is also true for a website and for an app on your phone. The daily limits and the choice of AI still hold, but there is no setting that gives an app less than the AI's full set of tools.
- **A question can try to trick your AI.** Text that an app sends, and pages that the AI reads on the web, can try to make it do something else. With every tool available, such a trick can do real things on your computer. This is the same risk as when you use the AI yourself on text from strangers.
- **A website sees the answers.** The website gets everything that your AI answers to its questions. It also sees which of your AIs are ready, their models, and how many questions it has left today.
- **Whoever has your unlocked phone can ask your AI,** until you remove the app on the AnyOwl page.
- **Searching can cost extra.** Some companies take money for each search with an API key, and OpenCode searches with Parallel, another company. Searching is on by default like every other tool; the AI's page says what a search costs and who does it.
- **GitHub Copilot writes down each question on your computer.** AnyOwl deletes the question from Copilot's list after the answer. Copilot's own database file can still contain parts of the text for some time.
- **Antigravity keeps a record of each question too.** AnyOwl deletes the conversation after the answer. Antigravity's own folder can still contain the text. Antigravity also starts the MCP servers that you gave it, and an app's question can use them, like every other tool.
- **On Linux and Mac, a command that hides very carefully can continue after a stop.** It would need a new session with an empty environment.
- **Programs that run as you** can do everything that you can do. AnyOwl does not protect you from a program that you installed yourself.
- **A key for a service in your own network can travel without encryption.** This happens only if you enter an address that starts with `http://`. For all other addresses, AnyOwl sends a key only over `https`.
- **If you delete a conversation,** AnyOwl deletes its own part. The company's program may keep its own record, as it does when you use it yourself.

What AnyOwl keeps, and what leaves your computer: [Privacy](privacy.md).

## Found a problem?

Please tell us in private first: [how to report it](https://github.com/limulidae/AnyOwl/blob/main/.github/SECURITY.md).
