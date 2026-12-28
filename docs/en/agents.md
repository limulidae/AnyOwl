# With a coding agent

Paste this into Claude Code, Codex, Cursor or whichever you use, in the folder of your app:

```text
Link this app to ai-porter, so that it is answered by the AI its user already has.

Read https://raw.githubusercontent.com/limulidae/ai-porter/main/llms.txt first. It says which page to read next: one for a website, one for a program that runs on the user's own computer. Decide which this app is.

- Use the package for JavaScript or Python. For any other language copy from the example in that language and keep its behaviour.
- Put it behind one small module of its own, so that the rest of the app only calls "ask".
- Show the user `message` and `fix` of an error as they are.
- Do not ask for folders, commands or the web unless this app cannot do without.
- For a website: keep the SHA-256 of tokens in our database, never the token; use our sign-in for the account; then run `ai-porter check-site` and fix what it finds.
- For a program: run it against `ai-porter` and show me the answer it got.

Tell me what you changed, and what I have to do myself.
```

[llms.txt](https://raw.githubusercontent.com/limulidae/ai-porter/main/llms.txt) is this documentation in one short page for machines.
