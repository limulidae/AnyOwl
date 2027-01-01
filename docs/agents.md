# With a coding agent

Open Claude Code, Codex, Cursor or another coding agent in the folder of your app. Then paste this:

```text
Connect this app to AnyOwl, so that it uses the AI that its user already has.

Read https://raw.githubusercontent.com/limulidae/AnyOwl/main/llms.txt first. It says which page to read next: one is for a website, one is for a program that runs on the user's own computer. Decide which of the two this app is.

- Use the package for JavaScript or Python. For any other language, copy the example in that language and keep its behavior.
- Put the code into one small module, so that the rest of the app only calls "ask".
- Show `message` and `fix` of an error to the user without changes.
- Every tool the AI has is available by default: web search, files, commands and connected tools. Name a `folder` in a question when the work belongs in one; without one, a program works in the person's home folder. Read `can` in the status to see what the AI itself can do, and show `sources` where an answer has them.
- For a website: store the SHA-256 of tokens in our database, never the token. Use our sign-in for the account. Then run `anyowl check-site` and fix the problems it finds.
- For a program: run it with `anyowl` and show me the answer it got.

Tell me what you changed, and what I have to do myself.
```

[llms.txt](https://raw.githubusercontent.com/limulidae/AnyOwl/main/llms.txt) is a short, one-page version of this documentation for AI agents.
