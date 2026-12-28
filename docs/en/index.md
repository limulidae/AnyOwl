# Let your app use the AI its person already has

People pay for Claude, ChatGPT and others, or run open models at home. With ai-porter your app can be answered by those. You pay for no AI and hold no keys. The person lends you their AI, and nothing else.

<!-- cards -->
[I'm building a website](website.md)
Your server gets one WebSocket address. The person's computer calls it.

[I'm building a program](program.md)
It runs on the person's own computer: desktop, command line, a script, a local server.

[I just want to use it](use.md)
Install it, link an app, decide what each may do.

[I use a coding agent](agents.md)
One prompt to paste. It does the linking for you.
<!-- /cards -->

## How it fits together

```
your website  ◀── WebSocket ──┐
                              │      ┌─ Claude Code, Codex …   the plan they pay for
                          ai-porter ─┼─ an API key             the companies' own APIs
                              │      └─ Ollama, LM Studio …    open models on their computer
your program  ─── HTTP ───────┘
              the person's own computer
```

ai-porter is a small program on the person's computer. It runs the AI companies' own programs, unchanged, with the sign-in the person made there. It never reads that sign-in, and never pretends to be one of those programs. Your app asks in one way, whichever AI answers.

## What the person decides

- **Whether you are linked at all.** They are asked once, and can unlink you with one press.
- **What you may do.** Words are the beginning. Searching the web, one folder, or commands are given separately, and websites never get folders or commands.
- **How much.** Questions a day, tokens a day, or how much of their plan has to stay for themselves.
- **Which AI answers you.**

## Good to know before you begin

- The answer comes from their computer. When it is off, there is no answer; you are told so plainly.
- Nothing stands in between: a website needs a server that can hold a WebSocket open. [What that means for your host](website.md#where-your-site-runs)
- Companies have rules about their plans. Some do not want public websites to be served by their customers' plans. ai-porter shows the person each rule, and [the table of every way in](ways.md) says what each company writes. For a public site, read it first.
