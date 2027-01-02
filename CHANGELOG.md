# What is new

## Unreleased

- **An app that may choose sees every AI you have ready, paid ones too.** Nothing is held back for costing money per question; untick one under **Change** if you do not want the app to take it.

## 0.2.0

- **Settings has a debug log you can download or copy,** for whoever helps you when something does not work. It says how connections were built, what was sent in kind and size, and how each AI's program was started and ended. Questions and answers are counted, never written, and tokens, keys and pairing codes are hidden. It is kept in `debug.log` beside AnyOwl's other files, at most 5 MB in each of 3 files.
- **Use the AI on your computer from your phone, from anywhere.** Press **Add an app**, then **An app on your phone**, and scan the picture with the camera. A page opens on the phone, you press **Allow** on the computer, and you can ask. No account, nothing to install, no open port. Phone and computer talk directly and encrypted, and a phone gets only answers. For makers: [connect an app on the phone](docs/phone.md).
- **AnyOwl tells you when there is a newer version.** Its page says what is new, and you press **Update**. Your apps and settings stay. Nothing is installed without your press, and you can switch the daily look off.
- **Two sample apps come with AnyOwl, connected and ready to try.** On a new install, **Small talk** and **Sum up** are there on the page, so you can ask your AI at once and see how the limits work. They may only ask questions, and you can pause or remove them; removed, they do not come back. The Microsoft Store version brings none, because the Store does not let it install other programs.
- **An app may choose the AI and the model for each question, when you allow it.** Switch it on for an app and tick which of your AIs it may choose from. The app then sees those AIs and their models, and its choice counts. An AI that costs money for each question is there only if you tick it yourself. For makers: [choosing the AI and model](docs/program.md).
- **The page says plainly which tools are on and which are off.** Tools are off unless you allow them for an app: search the web, work in folders, run commands. Each AI's page shows the state of each, and says when a limit is the AI's own, not AnyOwl switching something off.
- **A model is chosen once, and how hard it thinks apart.** Where an AI offers the same model at several efforts, the list holds the model once, and the effort is its own choice.
- If a computer has an AI's program twice, AnyOwl takes the copy that works, not merely the first one it finds.
- **Adding an app is shown in a picture.** The help page opens with the four ways side by side: a website or program, your phone, an app that asks for an OpenAI key, and an app on GitHub.
- **Your AIs can search the web for your apps.** Claude Code and Codex could already. Now Antigravity, Grok, Copilot and OpenCode can too, and with an API key OpenAI, Claude, Grok, OpenRouter, Z.AI and Venice. A new app may search unless you turn it off. For the apps you already have, the page asks you once. Some companies take extra money for each search with a key: those stay off until you switch them on, beside the price. OpenCode searches with another company, Parallel, and has such a switch too.
- **The page of each AI says what it can do:** search, work with files, run commands, and what it cannot.
- **Antigravity works in a folder** that you give to an app, if you also allow the app to run every command.
- For makers of apps: answers name the pages they rest on in [`sources`](spec/README.md#being-answered), and `web_search_options` works in OpenAI's format.
- **AnyOwl supports Antigravity,** through Google's own program `agy`. Its page shows every limit of your plan, for each kind of model. It also says what Google's terms allow and what they leave open. Apps that use OpenAI's format cannot use it, and it never answers in place of another AI.
- **There is a package for Fedora, Red Hat and openSUSE.** AnyOwl then gets its updates together with your system.
- **On Linux you can install AnyOwl with Homebrew.** One line installs it, and Homebrew brings the newer versions. On a Mac, the line now names the cask: `brew install --cask limulidae/anyowl/anyowl`.
- **There is a source for Arch Linux.** You add it once, and pacman installs AnyOwl and brings its updates together with your system's own. The package and the list are signed, and pacman takes only what AnyOwl itself gave out.
- **An owl by the clock shows that AnyOwl runs,** on Windows, in the menu bar of a Mac, and on most Linux desktops. You see whether an app is asking, whether everything is paused, and whether something needs you. Press it to open the page, or pause everything in its menu.
- **Install an app from its address on GitHub.** Press **Add an app**, then **Install an app**, and enter the address that its maker gave you. AnyOwl says whose it is, downloads it when you press **Install**, and compares it with what GitHub knows. Your system checks it as every download. It is on the page then, where you open and remove it. For makers: [how a repository offers its apps](spec/apps.md).
- **You can open your apps again from the page.** Each app that AnyOwl installed has **Open** on its card, and the card says whether it is open or closed. You also find it in the Start menu, in the Applications folder of your home folder on a Mac, or in the menu of your Linux desktop, and in the menu of the owl by the clock. A website has **Open** too. Of a program that AnyOwl did not install, the card says no longer that it is connected, because AnyOwl cannot see that.
- **You see which app talks to which AI, and which way it goes.** Each question is a small drop with the letter and the colour of its app. It goes from the app through the owl to the AI, open while it asks and filled when the answer comes back. A line on which nothing moves is grey, and a lost connection is dotted.
- **An AI is on the page only when its own program answers.** Before, a file with the same name was enough: some editors put one there for Copilot that only offers to install it. An AI that worked and does not start any more stays there and says so.
- **Update is there only when there is something newer.** For each AI program you see whether you have the newest version, and if not, which one you get. If AnyOwl cannot find out, it says so.
- **The models of LM Studio, Ollama and the others are listed as in the program itself.** Each model is there once, with its size, and you see which one is loaded. Models that cannot chat are not in the list. If you choose none, the one that is loaded answers, or else the smallest.
- **Every page shows which AnyOwl runs,** and so does the menu of the owl by the clock. Press it to see what this version brought. If there is a newer one, it stands beside it.
- **The page of each AI shows your plan as the company's own page does.** Its own program tells it: the account, every limit with how much is used and when it starts again, and what you used beyond the plan. Grok 2, GitHub Copilot, OpenCode and Ollama tell it now too. What only the company's page shows is said in a sentence, with a link. Only you see all that. No app gets it.
- **With an API key you see your balance and what you spent,** where the company tells it: OpenRouter, DeepSeek, Moonshot, SiliconFlow, Novita, Vercel, Venice, Ollama Cloud, MiniMax, Together, DeepInfra and Baseten.
- **Codex and OpenCode show their words while they are written.** Before, their answers appeared in one piece at the end. In a folder they still do. If one of your own Codex settings is in the way, the page says which.
- **Answers begin sooner.** AnyOwl opens the AI's program while you still write, if the app says that you do, and after each answer in a conversation. The AI is not asked before you send your question, and nothing is counted. On battery, or when memory is short, it does not do so. For makers of apps: [`soon`](docs/program.md#a-quicker-first-word).
- If you gave Codex an API key, AnyOwl no longer says that you are not signed in.
- The install line does not put an older AnyOwl over a newer one, such as one built from the code, without asking. Windows' list of installed apps says which one runs.
- An AI program that answers slowly is asked again, and is not called too new. Where a version really is too new, the page says which one is here and up to which one AnyOwl knows it.
- An answer is done at its last word. Before, it waited until the AI's program had closed.
- A conversation with Copilot remembers everything, also after the second question.
- If the limit of your plan is reached, the page says so, and when the AI can answer again.
- "Everything works" is on the page only when it is true for every AI that you see there.
- If a key for Gemini is wrong, AnyOwl asks for another one, instead of saying that Gemini does not work.
- What an update downloaded is deleted when the update is done.
- On Linux, `sudo apt remove anyowl` takes everything out. Before, each later look for updates complained about AnyOwl.
- On Linux you can change from the one line to the package. The package goes on with your apps and settings, and no second AnyOwl stays.
- On a Linux desktop, the buttons that open a window also work after the computer was started again, and in the newer terminal programs.
- On a Linux server, AnyOwl goes on when you sign out. It also says how to open its page on your own computer, and that works beside an AnyOwl there.
- AnyOwl also starts when you sign in to a Linux desktop without systemd.
- **Choose a folder** works on more Linux desktops. Where there is no window for it, you can type the folder's path.
- On Windows there is never more than one AnyOwl. Install it another way, or for everyone, and the older copy goes. Your apps and settings stay.
- On Windows, an update closes the running AnyOwl first, and opens the page when it is done. If something goes wrong, the old one goes on.
- On Windows, the line for PowerShell says each step. If another program is in the way, it names it.
- On a Mac, an old download that you open again no longer takes the place of a newer AnyOwl. You can move AnyOwl into another folder, and it stays.
- A Mac shows "AnyOwl" and the owl beside what starts when you sign in, and no longer the name of a person.
- On a Mac that several people use, each has an AnyOwl of their own.
- After you install it with Homebrew, the command `anyowl` works in every terminal.
- AnyOwl needs macOS 13 or newer. Before, INSTALL.md said macOS 12.

## 0.1.1

- AnyOwl is navy blue now, instead of green. The owl stays yellow.
- On a Mac you can install it with Homebrew: `brew install limulidae/anyowl/anyowl`
- On Windows, Grok answers many seconds sooner.

## 0.1.0

This is the first version of AnyOwl. Any app can use the AI that you already have, and you decide what each app may do.

- **Use the plan you pay for:** AnyOwl supports Claude, ChatGPT, GitHub Copilot and Grok, through each company's own program. It never sees your sign-in.
- **Or something else:** a key from an AI company, or a free AI on your own computer. [All supported AIs](https://github.com/limulidae/AnyOwl/blob/main/docs/ways.md)
- **Connect an app with one button:** press **Allow** on the AnyOwl page. Press **Remove**, and the app is out again.
- **Stay in charge:** an app gets only the answers. You set how many questions it may ask, and you see what it asked.
- **See what is used:** how many questions each app asked, and the tokens of each AI, today and over 7 or 30 days.

An app has to support AnyOwl, or let you enter an OpenAI address and key. AnyOwl does not tell you yet when there is a newer version.
