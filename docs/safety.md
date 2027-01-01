# What AnyOwl protects, and what it does not

AnyOwl makes one promise: an app gets only the answers, and nothing else.

## How AnyOwl keeps this promise

- **If an app may only get text, the AI cannot do anything on your computer.** AnyOwl starts the company's program without any tool that reads, writes or runs something. We test this with the real programs. The test answers try everything that a text from a stranger could make an AI try. If an AI still tries to use a tool, there is none. As soon as AnyOwl sees such a try, it ends the question and deletes the answer.
- **Searching the web opens nothing on your computer.** The search runs at the AI's company, or, with OpenCode, at Parallel. The AI gets the results as text, and has no other tool because of it. The AnyOwl page asks you about this for each app, and you can turn it off there. If a company takes money for each search, or another company does the searching, the AI does not search until you switch that on.
- **Websites never get folders or commands.** They cannot even ask for them.
- **An app on your phone gets only words, like a website.** You let it in with a code that works once, and press **Allow** on the computer. After that, it has a key of its own. Phone and computer talk directly, and everything is encrypted. The meeting point where they find each other cannot read anything, and what it changes or replaces is thrown away. No port of your computer is open to the internet. If you remove the app on the AnyOwl page, its key works no more.
- **Keys in a folder stay unread.** In a folder that you give to an app, the AI cannot read files that usually hold keys or passwords, such as `.env` or `id_rsa`. It can do so only with a command that you allow, or if you let the app run every command without asking.
- **All questions go through the same check.** Every question meets the same permissions and the same limits, no matter how it reaches AnyOwl.
- **Your sign-in stays where it is.** AnyOwl runs the company's program and never reads its tokens. API keys are in a file that only you can read. AnyOwl sends a key only to the company it belongs to.
- **Your personal notes stay private.** Codex adds your personal `AGENTS.md` to every question. If you have this file, AnyOwl asks you to sign in to Codex once more, in a separate folder.
- **The AnyOwl page is only for you.** It answers only this computer, and no website can use it. You must give each browser access with the `anyowl` command.
- **AnyOwl never updates itself without you.** Once a day it reads two small files on GitHub: one says which AnyOwl is the newest, and the other says how newer versions of the AIs work. It asks for the same two addresses on every computer, and sends only its own version. Both files are signed, and AnyOwl ignores them if the signature is wrong. A newer AnyOwl is downloaded only when you press **Update**. AnyOwl opens it only if it is exactly the file that the signed note names. To switch the daily look off: **Settings**, **Look for new versions by itself**.
- **Stop really stops.** AnyOwl ends the program and everything that the program started. Only then does it say that the question is stopped.

## What you should know

- **A website sees the answers.** The website gets everything that your AI answers to its questions. It also sees which of your AIs are ready, their models, and how many questions it has left today.
- **Whoever has your unlocked phone can ask your AI,** until you remove the app on the AnyOwl page. They get answers, and nothing from your computer.
- **A question can try to trick your AI.** If the app may only get text, the AI has no tool to do what such a question says. If you give an app a folder or commands, such a question can do more. Give these permissions only to programs that you trust.
- **An AI that searches reads pages from strangers.** Such a page can try to trick it, as a question can. If the app may only get text and search, the worst is a wrong answer, or a search for something that stood in the question. If the same app also has a folder and commands, give it less.
- **Antigravity, Grok Build and OpenCode cannot ask you before a command.** They work in a folder only if you allow the app to run every command. A command can do everything that you can do, also outside the folder.
- **GitHub Copilot writes down each question on your computer.** AnyOwl deletes the question from Copilot's list after the answer. Copilot's own database file can still contain parts of the text for some time.
- **Antigravity keeps a record of each question too.** AnyOwl deletes the conversation after the answer. Antigravity's own folder can still contain the text. Antigravity also starts the MCP servers that you gave it, but an app's question cannot use them.
- **On Windows, the Codex sandbox blocks writing, not reading.** Commands that Codex runs there can read everything that you can read, also files with keys. So on Windows, Codex works in a folder only if you allow the app to run commands. On Mac and Linux, it can read only the folder and the system's own files.
- **On Linux and Mac, a command that hides very carefully can continue after a stop.** It would need a new session with an empty environment.
- **Programs that run as you** can do everything that you can do. AnyOwl does not protect you from a program that you installed yourself.
- **A key for a service in your own network can travel without encryption.** This happens only if you enter an address that starts with `http://`. For all other addresses, AnyOwl sends a key only over `https`.
- **If you delete a conversation,** AnyOwl deletes its own part. The company's program may keep its own record, as it does when you use it yourself.

What AnyOwl keeps, and what leaves your computer: [Privacy](privacy.md).

## Found a problem?

Please tell us in private first: [how to report it](https://github.com/limulidae/AnyOwl/blob/main/.github/SECURITY.md).
