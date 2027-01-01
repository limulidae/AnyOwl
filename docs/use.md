# Use AnyOwl

Do you pay for Claude or ChatGPT? With AnyOwl, your other apps can use that AI too. You do not pay twice, and the apps never see your sign-in. No plan? A key from an AI company works too, or a free AI that runs on your own computer.

![The AnyOwl page: your AI on the left, your apps on the right, and AnyOwl on your computer between them](images/page.jpg)

AnyOwl runs in the background. It has one page in your browser, and you decide everything there:

- **An app gets only the answers.** It never sees your sign-in. Every tool is available by default: web search, folders and commands included.
- **You set the limits:** how many questions a day, and how much of your plan.
- **You see what was asked,** and you can pause or remove an app at any time.

**An owl shows that AnyOwl runs.** Press it to open the page. Its menu can pause everything, and quit AnyOwl.

- **On Windows** it sits by the clock. Windows hides it behind the small arrow. Drag it onto the taskbar, and you always see it. The menu opens with the right mouse button.
- **On a Mac** it sits in the menu bar. The menu opens with the right mouse button.
- **On Linux** it sits in the bar of the desktop, if the desktop has a place for it. Ubuntu and KDE have one.

A bubble beside the owl means that an app is getting an answer. Closed eyes mean that everything is paused. An arrow means that there is a newer AnyOwl, and a red mark means that something waits for you. You can switch the owl off in the settings.

## Install, update, remove

[How to do this on Windows, Mac and Linux](../INSTALL.md)

## Add your AI

AnyOwl looks for the AI on your computer and shows it on its page. If nothing is there, the page asks what you have:

- **A plan you pay for,** for example Claude or ChatGPT. Press **Install**. AnyOwl installs the company's own program and then asks you to sign in. The sign-in opens in your browser. AnyOwl never sees it.
- **A free AI on your computer.** Install Ollama or LM Studio and download a model in it. AnyOwl finds it by itself.
- **An API key.** Choose the company and paste your key. The key stays on this computer, and AnyOwl sends it only to that company.

Press **Test** to see that it answers. If the AI needs an update, press **Update**.

## Add an app

Two sample apps come with AnyOwl, so that there is something to try at once: **Small talk**, a small chat with your own AI, and **Sum up**, which tells you in a few sentences what a text file says. At the first start AnyOwl downloads them from [their repository on GitHub](https://github.com/limulidae/anyowl-sample-apps) and connects them ready to use, with a limit of questions a day. Open one from its card. You can pause or remove a sample app like any other app, and one you remove does not come back. If GitHub cannot be reached at the first start, its card says so and offers to try again. (In the Microsoft Store version they do not come, because the Store does not let AnyOwl install apps of others.)

For your own apps there are four ways, one for each kind of app. The picture shows them all; the words under it say the same, with the parts to watch.

<p><picture>
  <source media="(prefers-color-scheme: dark)" srcset="images/add-dark.svg">
  <img src="images/add.svg" width="800" alt="Four ways to add an app. A website or program: press its owl button, check the four characters match, press Allow. Your phone: Add an app, scan the QR code, press Allow on the computer. An app that asks for an OpenAI key: Add an app, Other ways, copy and paste. AnyOwl answers instead. An app on GitHub: Add an app, enter the repo address, press Install.">
</picture></p>

### 1. A website or program

Choose this when the app has an AnyOwl button. Press it, and the request appears on the AnyOwl page. If the page shows a code with four characters, the app must show the same code — that is how you know the request really comes from that app. Then press **Allow**.

### 2. Your phone

Choose this to ask from your phone, from anywhere. Press **Add an app**, then **An app on your phone**, and scan the picture with the camera of the phone. A page opens there; press **Allow** on the computer. The computer must be on and awake. If your phone says that there is no direct connection, [this helps](phone.md#when-no-direct-connection-is-possible).

### 3. An app that asks for an OpenAI key

Choose this when an app only lets you type an address and a key, the way it would ask OpenAI. Press **Add an app**, then **Other ways**. AnyOwl gives you an address and a key of its own — copy both into the app. The app thinks it asks OpenAI; AnyOwl answers instead, with your AI. Your OpenAI account is not part of it.

### 4. An app on GitHub

Choose this when the maker of an app offers it on GitHub. Press **Add an app**, then **Install an app**, and enter the address that you got from its maker. AnyOwl says whose app it is before it installs it. It does not check what an app does, so install only what you trust. To open it again later, press **Open** on its card, or take it from the Start menu, the Applications folder of your home folder on a Mac, or the menu of your Linux desktop. To take it away again, click the app and press **Remove from this computer**.

Whichever way you chose, the page says in a few sentences what the app can do. Every tool is available to it by default, so connect only apps you trust. Click an app at any time to change its limits or its AI, to pause it, or to remove it.

You choose which AI answers an app. If you would rather let the app itself pick, for each question, which of your AIs and which model answers, press **Change** and switch on **Let this app choose the AI and model for each question**, then tick the AIs it may take. An AI that costs money for each question is only taken when you tick it, so it is not in the app's AI choice until you do; the app's card names the ones left out. The sample apps work the same way. Your limits for the app still hold.

## What each AI can do

Click an AI, and its page says what it can do: search the web, work with files, and run commands. This depends on its own program or company, and every tool it has is available to every app by default, without asking you first.

- **Programs** such as Claude Code, Codex, Antigravity, Grok Build, GitHub Copilot and OpenCode work in the folder an app names, or in your home folder when it names none, with their whole tool set: files, commands, web, and the tools you connected to them, such as MCP servers, skills and plugins.
- **An AI with an API key, or a free AI on your computer,** has no tools of its own and only writes. It searches the web where its company offers search.
- **Some companies take extra money for each search** with an API key, and **OpenCode** searches with Parallel, another company. Searching is on by default; the AI's page says what a search costs and who does it. If you connected a key for Parallel in OpenCode, it is used.

So what an app can do depends on the AI you chose for it, not on a setting in AnyOwl. Connect only apps you trust, and use the daily limits and the choice of AI to keep an app in bounds.

## See your plan

Click an AI to see what its own program says about your plan: the account, how much is used of each limit, and when it starts again. With an API key you see your balance and what you spent, if the company tells it. What a company shows only on its own page, AnyOwl says so, with a link to that page.

## See what each app uses

The **Usage** page shows which app uses your AI the most: today, in the last 7 days, or in the last 30 days. Click an app to see each day, which AI and model answered, and its limits. You can change the limits there.

- **Questions** are added up over all your AIs.
- **Tokens** are how an AI measures text. Each AI counts them in its own way, so AnyOwl shows them for each AI separately. Some AIs do not report them.
- **Text that an AI reads again** from its cache is shown separately, because it usually weighs much less. The limit **Tokens a day** does include it.
- **The percentages compare your apps with each other.** No AI company tells how much of your plan one app has used, so AnyOwl does not show it.

## What AnyOwl stores

AnyOwl stores its data in one folder, `.anyowl`, in your home folder. Each program that you connect stores its own token, usually in `~/.config/<name of the program>/`. `anyowl uninstall --all` does not delete these files, but the tokens in them no longer work. Claude Code, Codex and similar programs may keep their own records, as they do when you use them yourself. The history of questions stays on your computer for 14 days. You can delete it. You can also choose that AnyOwl does not keep the text. The numbers on the **Usage** page stay for 60 days: how many questions and tokens each app used on each day, without any text. If you remove an app, its name and numbers stay for that time. **Start counting from zero** on that page deletes them all.

AnyOwl does not tell anyone how you use it. It connects to the websites you connected and to the AI companies you set up. Once a day it also checks whether it can support newer versions of the AIs. You can turn this check off in **Settings**.

## On a server without a screen

```sh
anyowl page
# http://127.0.0.1:7717/#ticket=…
```

On your own computer, run this command. Then open the address that `anyowl page` printed. The address works once, for five minutes.

```sh
ssh -L 7717:127.0.0.1:7717 you@server
```

## Two computers

Connect both computers to the same account on a website. The computer that connected last and is ready answers. If it disconnects, the other computer answers the next question.

## Commands

```
anyowl                       open the page (and start AnyOwl if it is not running)
anyowl status                show if AnyOwl runs, your AIs and your apps
anyowl check claude          test an AI with three short questions
anyowl link SITE CODE        connect a website with the code it shows
anyowl page                  print an address that opens the page in another browser
anyowl check-site SITE CODE  for developers: test the AnyOwl connection of a website
anyowl start | restart | stop
anyowl install               start AnyOwl when you sign in
anyowl uninstall             remove AnyOwl (--all also deletes everything it stored, and the apps it installed)
anyowl version
```
