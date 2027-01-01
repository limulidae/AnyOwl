# Privacy

AnyOwl runs on your computer. There is no AnyOwl account, and nothing that you ask goes through a server of AnyOwl. The makers of AnyOwl get none of your data: no questions, no answers, no keys and no statistics.

## What stays on your computer

AnyOwl keeps its data in one folder, `.anyowl`, in your home folder:

- **The apps that you connected**, and what you allow each of them.
- **Your API keys**, if you entered any.
- **The history of questions and answers.** Each time AnyOwl starts, it deletes what is older than 14 days. You can delete it on the AnyOwl page. You can also choose that AnyOwl does not keep the text.
- **Conversations** that an app continues with an AI. Each time AnyOwl starts, it deletes those without a question in the last 60 days.
- **What each AI can say about your plan:** only the names of the fields in its last answer, such as `usedPercent`. The plan, the account and the amounts themselves are never written down.
- **Numbers** of the last 60 days: how many questions and tokens each app used on each day, without any text.

## What leaves your computer

- **To the AI that you chose:** when an app that you allowed asks a question, AnyOwl gives the question to that AI. A question can contain personal information, if you or the app put it there. The AI is a company's own program, a company's API, or a model on your own computer. The company handles the question under its own privacy policy and the terms that you have with it. With a model on your own computer, the question stays there. Every tool is available by default, so the AI can also send search words to its company, or with OpenCode to Parallel, and can read files and run commands on your computer when a question leads it to.
- **To the app that asked:** it gets the answer. It also sees which of your AIs are ready, their models, and how many questions it has left today. It never gets your account, your key or your sign-in. AnyOwl asks the program of an AI which plan and account it uses and how much of it is used, and shows that only on your own page. If you entered an API key and the company offers it, AnyOwl asks that company for your balance and what you spent, with your key. That costs nothing.
- **To GitHub:** once a day, AnyOwl asks GitHub whether there is a newer AnyOwl and a newer list of supported AIs. GitHub sees the address of your internet connection and which AnyOwl version asks, and nothing about you, your apps or your questions. You can switch this off on the AnyOwl page. A newer AnyOwl is downloaded only when you press **Update**. If you press the button that installs an AI, AnyOwl downloads that AI from its company. If you install an app, AnyOwl asks GitHub for the address that you entered and downloads the app from there. As with every download, these companies see the address of your internet connection.
- **If you connect an app on your phone:** phone and computer find each other at a meeting point of AnyOwl, which runs at Cloudflare. Your computer keeps a connection to it as long as an app on a phone is on your AnyOwl page. It sees the address of your internet connection and that of the phone, and that the two look for each other. What they leave there for each other is sealed, and it stores nothing. A second service of Cloudflare tells each of them its own address. Questions and answers go directly between the two, encrypted. The app on the phone learns the name of your computer. You can use another meeting point, or one of your own.
- **To the makers of your AI programs:** once a day, while its page is open, AnyOwl asks which version of a program is the newest. It asks the company, or npm, Homebrew or WinGet if the program came from there: `downloads.claude.ai`, `releases.openai.com`, `opencode.ai`, `antigravity-cli-auto-updater-974169037036.us-central1.run.app` (Google), `registry.npmjs.org` and `formulae.brew.sh`. Grok Build's program and WinGet ask by themselves. They see the address of your internet connection and the name AnyOwl. The switch **Look for new versions by itself** turns this off too. AnyOwl then asks only when you press **Check again**.

AnyOwl sends nothing else. It has no advertising and no tracking, and it sells nothing.

## Delete your data

Remove an app on the AnyOwl page, and it can no longer ask. To delete everything, remove AnyOwl and then delete the folder `.anyowl` in your home folder. The AI companies and their programs may keep their own records. Ask them about those.

## Children

AnyOwl is not made for children.

## Questions and changes

Ask us on [GitHub](https://github.com/limulidae/AnyOwl/issues). Everybody can read what you write there, so leave out personal information. If this page changes, the [history of this page](https://github.com/limulidae/AnyOwl/commits/main/docs/privacy.md) shows what is different.

Last changed: 30 December 2026.
