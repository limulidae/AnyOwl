# The owl protocol, version 1

With this protocol, any app can get answers from the AI that a person already has. This folder contains the whole protocol. You can read it, and implement either side of it, without the code of AnyOwl.

- `README.md`: this text
- `http.openapi.json`: the local HTTP interface, for code generators
- `messages.schema.json`: every message and event, as JSON Schema
- `errors.json`: every error, what it means and what to do
- `phone.md`: how an app on a phone connects from any network, with the example `phone.json`
- `apps.md`: the list with which a repository offers its apps for installation
- `cases/`: test conversations that every implementation must handle correctly

There are two sides. The **owl** is a program on a person's computer, such as AnyOwl. It runs the person's AIs and makes sure that each app does only what the person allowed. The **app** asks questions. It never learns which account, key or sign-in is behind an answer.

There are two ways to connect. The questions are the same in both. For an app on a phone there is [a third one](phone.md).

```
A program on the same computer          A website

  app ──── HTTP ────▶ owl             site ◀──── WebSocket ──── owl
     127.0.0.1:7717                       wss://your.site/owl
```

A program calls the owl. For a website, the direction is reversed: the site has one WebSocket address, and the owl on the person's computer connects to it. No port is opened on the person's network, and there is no server in between.

## Asking

A question is the same JSON over HTTP and over the WebSocket.

| Field | | |
| --- | --- | --- |
| `text` | string | The question. This is the only required field. |
| `id` | string | Your own name for the question: letters, digits and `. : _ -`, up to 80 characters. If you send the same `id` again, it is the same question and is answered once. Required over a WebSocket. Over HTTP, a question without an `id` stops when you close the connection. |
| `system` | string | Who the AI is and what it must do. Put your instructions here, and other people's words in `text`. |
| `schema` | object | A JSON Schema. The answer is then one JSON value that matches it, in `json`. If the answer does not match, you get the error `wrong_format`. A mistake in the schema itself gives `bad_request` before the AI is asked. |
| `images` | list | `{"type": "image/png", "data": "<base64>"}` |
| `web` | bool | The AI may search the web, if it finds that it needs to. Needs that permission. |
| `remember` | bool | Keep this as a conversation. The answer contains its name in `conversation`. Together with `after`, this field changes nothing. |
| `after` | string | Continue that conversation. The answer contains the same name again. |
| `folder` | string | Work in this folder. Give the full path on the owl's computer. Needs that permission. Never available to websites. With `folder` alone, the AI only reads: it changes nothing, starts nothing and has no network. |
| `write` | bool | The AI may change files in the folder. |
| `commands` | bool or string | The AI may run commands. `true` means as far as the person allowed. A word means no more than that for this question: see [Commands](#commands). |
| `connected` | bool | The AI may also use the tools that the person connected to it, such as their mail. It needs `commands`. With `ask`, the person is asked before each use. With `yes`, these tools are always there. They do not work inside a sandbox. |
| `effort` | string | How hard it should think: one of `none`, `minimal`, `low`, `medium`, `high`, `xhigh`, `max`, `ultra`, `persistent`. Each AI offers its own of these; the page shows the ones the chosen AI has. This is a preference. An AI that has no such setting ignores it. |
| `ai`, `model` | string | A preference for one AI, or for one of its models. The person's own choice has priority — unless the person let this app choose (`choose` in `needs`, allowed on the page): then `ai` and `model` decide for this question, among the AIs allowed to the app. An AI that is not allowed, or a model it does not have, is an error (`not_allowed`, `cannot`), and no other AI is taken instead. An AI that costs money for each question is only chosen when the person allowed it for this app by name. Without that permission it is better to leave these fields out: ask for what you need, not for a brand. |
| `only` | bool | Only the AI named in `ai` may answer. If it cannot, or if the person chose another AI for this app, you get an error, and the question is sent to no AI. With `model`, the same holds for the model: no other model answers, also not one that the person chose. In OpenCode, whose models can come from several companies, helpers with a model of their own stay off too. Claude Code and Codex may still use a smaller model of the same company for small steps. |
| `minutes` | number | The time limit, from 1 to 240. The default is 20. Time spent waiting for the person or for other questions does not count. |
| `title` | string | What the person sees in their list. Without it, they see the beginning of `text`. |
| `private` | bool | Do not keep the text in the person's history. The question is still listed. |
| `seen` | number | Use this when you ask again after a lost connection: the `n` of the last event that you received. |

### Commands

These are the words for `commands`, in a question and in `needs`. Each one allows more than the one before.

| | |
| --- | --- |
| `no` | No commands |
| `ask` | The person is asked before each command. |
| `ask_or_box` | The same, but an AI that cannot ask uses its sandbox. |
| `box` | Commands run without asking, inside the AI's own sandbox: in the folder only, and without a network. |
| `yes` | Every command runs without asking. |

The lower one of the two counts: what the person allowed the app, and what the question says. The person can allow an app something else with one AI. This is in `commandsFor`, and then it counts for this AI. So an app that may do everything can still ask one question that must not act. `can.commands` lists the ways that each AI supports. An AI without `no` in this list cannot be kept from running commands, so it works in a folder only if commands are allowed. If the AI does not support the way that is left, you get the error `cannot`.

### Files that hold keys

In a folder, the AI cannot read files that usually hold keys or passwords, such as `.env`, `*.pem`, `id_rsa` and `credentials.json`. This is always so, and an app cannot change it. There are two exceptions: a command that the person allows after `ask`, and `yes`, where commands can read everything.

## Saying that a question comes

An AI's program needs a moment to open, from a third of a second to two seconds. If your app says a little earlier that a question comes, that moment is over when the person has written it. Send `POST /v1/soon`, or `soon` over the WebSocket, when the person begins to write. Give the same fields that you will ask with, such as `system`, `after` or `remember`, but no `text`.

- It is only a hint. There is no answer to it: HTTP gives 204, and the WebSocket nothing. An owl that does not know it answers 404 or stays silent, and every question works without it.
- No AI is asked. It does not count as a question, and the person does not see it as one.
- The owl decides whether it opens a program. It keeps few of them, and for two minutes at most. On a battery, or if the computer is short of memory, it opens none.
- If the question then has other fields, the opened program is not used.
- You can send it again while the person writes. Every five seconds is enough.
- After an answer in a conversation you do not need it. The owl then expects the next question by itself. Only for a conversation in a folder on Windows it waits for your hint, because Windows does not remove a folder in which a program is open.
- `POST /v1/stop` also closes what was opened.

## Being answered

The owl sends events. Each event has the question's `id` and a number `n` that goes up by one. The last event is always `done` or `error`.

| `type` | |
| --- | --- |
| `start` | The `ai`, `name`, `model` and `modelName` that answer the question. `name` and `modelName` are what people call them, for example "Claude" and "Opus 5.6". |
| `text` | The next part of the answer, in `text`. Some AIs only give the whole answer at once: `can.stream` tells you which. |
| `doing` | The AI did something in the folder or on the web: `what`, `ok` |
| `waiting` | The person is being asked for permission: `what` |
| `moving` | The first AI reached its usage limit before it wrote anything, and the person allowed another AI to take over: `ai`, `name` |
| `done` | `text`, and `json` if you gave a schema; `ai`, `name`, `model`, `modelName`, `ms`; `conversation`; `did`, the list of what the AI did, each with `tool`, `what` and `ok`; `sources`, the pages on the web that the answer rests on, each with `url` and perhaps `title`, if the AI names them apart from the answer; `used`, the number of tokens (`in`, `out`), if the AI reports it |
| `error` | `code`, `message`, `fix` and sometimes `said`, which says exactly what was wrong. The AI company's own words are sent only to programs on the same computer, because they may name an account. If the question was refused before it started, `n` is 0. |

`message` says what happened, and `fix` says what to do next. Both are written for the person who uses the app. Your code should use `code`. All codes are in `errors.json`.

The `text` events are a preview of the answer. The `text` of `done` is the final answer. It contains the whole answer again, without spaces at the start and end. Show one or the other, not both.

An answer is kept for 20 minutes. If an app asks a lot, only its newest answers are kept: 200 of them, and 8 MB together. A question continues when the connection is lost. To end it, stop it. Only a question that you asked over HTTP without an `id` ends when you close the connection. Ask again with the same `id` and `seen`, and you get the rest. The question is asked again from the beginning only if the owl itself was restarted. Then `n` starts at 1 again, so accept a `done` or an `error` whatever its `n` is.

## What an AI can do

Check before you ask. `status` lists the AIs that may answer this app, in their order. The first one that is `ready` answers. A website sees only the AIs that are ready. A program on the same computer also sees the others that are there.

```json
{ "id": "claude", "name": "Claude", "way": "subscription", "ready": true,
  "can": { "stream": true, "images": true, "web": false, "continue": true },
  "models": [ { "id": "opus", "name": "Opus" } ] }
```

A model may carry `efforts`, like `["low", "medium", "high"]`: it comes in those efforts, and the `effort` of a question picks one. The model stands once in the list, not once for each effort.

`web` is true if this AI can search and the person allows it for your app. Its company may take money for each search, or another company may do the searching. Then `web` is false until the person switched it on. The search runs at the AI's company, so nothing on the computer opens a page.

Many AIs write the pages they used into the answer. Some name them apart from it: these are in `sources`. Show them, because some companies require it.

If you ask for something the AI cannot do, you get the error `cannot`. The owl never ignores such a field silently.

## The local HTTP interface

This is plain HTTP at `http://127.0.0.1`. The port is in the file `daemon.json`, in the folder `.anyowl` in the person's home folder (or in the folder that `ANYOWL_HOME` names): `{"port": 7717, "secret": "…"}`. The file exists while the owl runs and is removed when it stops. If there is no file, or nothing answers at that port, the owl is not running. Tell the person so, and do not try other ports. The port is usually 7717.

`GET /v1` answers `{"name": "anyowl", "version", "protocol"}` to anyone. With `?prove=<something random>`, it adds `proof`: the HMAC-SHA256 of that text with `secret` as the key, in hexadecimal. Only the person's own owl can compute it. On a computer that several people use, check it before you send a token.

Every error is one JSON object like an `error` event, even if you asked for a stream. 401 with `not_linked` means that the token does not work any more: connect again.

Requests that come from a web page (with an `Origin` header) are refused.

### 1. Connect, once

```
POST /v1/connect
{ "app": "Notes", "about": "Sums up your notes", "needs": { "web": true } }

202 { "status": "waiting", "id": "l_…", "check": "K7M2", "opened": true, "open": "http://127.0.0.1:7717/" }
```

The owl opens its page in the person's browser. Show the person `check`: the page shows the same four characters. If `opened` is false, the owl could not open a browser. Then ask the person to open the page at `open` themselves. Then wait:

```
GET /v1/connect/l_…?wait=25

200 { "status": "waiting" }        ask again
200 { "status": "yes", "token": "owl_…" }
200 { "status": "no" }
```

A request to connect is kept for 15 minutes, or for 2 minutes if your app stops asking about it. If you ask about a request that is gone, you get `not_found`.

You get the token only once. Keep it where only this person can read it. Send it with every other request: `Authorization: Bearer owl_…`.

`needs` is what you would like to have. The person may allow less. `status` tells you what they allowed.

| `needs` | |
| --- | --- |
| `web` | Search the web |
| `folders` | `[{ "path": "/home/me/project", "write": true }]` |
| `commands` | `ask`, `ask_or_box`, `box` or `yes`: see [Commands](#commands) |
| `commandsFor` | Another permission for single AIs, by `id`: `{ "opencode": "yes" }`. It is used instead of `commands` when this AI answers. |
| `daily` | Number of questions per day |
| `choose` | Choose the AI and model for each question yourself, with `ai` and `model` |
| `ais` | The AIs you would like to choose from, by `id`: `[ "claude", "grok-build" ]`. The person ticks which of them you may take. |

To ask for more permissions later, connect again and send the token.

### 2. Ask

```
POST /v1/ask
{ "text": "Say hello" }

200 { "type": "done", "id": "q_…", "text": "Hello!", "ai": "claude", … }
```

With `"stream": true`, you get one event per line (`application/x-ndjson`), as they happen.

| | |
| --- | --- |
| `GET /v1/status` | `ready`, `paused`, `left` (questions left today), `rights` (the permissions; with `share`, the percentage of the plan this app may use, `tokens`, the number of tokens per day, and `choose` with `ais`, whether and among which AIs this app may choose for each question), `ai` (each with `id`, `name`, `way`, `ready`, `can`, `models` with `id` and `name`, `choose` where this app may take it, and `default` on the one that answers when none is named), `default` |
| `POST /v1/soon` | Say that a question comes soon: see [Saying that a question comes](#saying-that-a-question-comes) |
| `GET /v1/ask/{id}?stream=1&seen=4` | Get a question that was asked before |
| `DELETE /v1/ask/{id}` | Stop the question. The response comes when nothing of it runs any more. A stop that arrives before its question also works. |
| `POST /v1/stop` | Stop all questions of this app |
| `DELETE /v1/conversations/{id}` | Delete a conversation |
| `DELETE /v1/connection` | Disconnect this app |

### For programs that use OpenAI's format

Set the base address to `http://127.0.0.1:7717/openai/v1` and the key to the app's token. The person can create such a key on the AnyOwl page. `chat/completions` (also streamed) and `models` are available. With the model `default`, the person chooses the AI. `claude` or `claude/opus` is a preference, and decides when the person let this app choose; `models` then lists exactly the combinations it may take. Tools and functions are refused with `cannot`.

## The door of a website

A website has one WebSocket address. It is `/owl` unless you choose another. Each message is one JSON object with a `type`. The owl sends the first message.

This is the minimum that a site needs. `line` is a connection, `say` sends one object as JSON, and the three maps stand for your database.

```js
line.on('message', data => {
  const m = JSON.parse(data)
  if (m.code) {                                    // The first time: the code that your page showed.
    account = codes.get(m.code)
    codes.delete(m.code)
    say(account ? { type: 'who', app: 'My site', account } : { type: 'refused' })
  } else if (m.type === 'agree') {                 // The person allowed it.
    const token = randomBytes(32).toString('hex')
    tokens.set(token, account)
    say({ type: 'linked', token })
  } else if (m.type === 'hello') {                 // Every time after that.
    account = tokens.get(m.token)
    say({ type: account ? 'welcome' : 'refused' })
    if (account) lines.set(account, say)
  } else if (m.type === 'text') show(m.id, m.text) // And answers, once you say { type: 'ask', id, text }.
})
```

This code is [a sample that you can run](https://github.com/limulidae/anyowl-sample-apps/blob/main/smallest-site). A real site must also keep its data when it restarts, and continue after a lost connection. The rest of this section explains how.

### 1. Connect the site, once

Make a code for the person who is signed in to your site. It must have at least 8 letters and digits, work only once, and expire after ten minutes. Then show a button that opens

```
anyowl://link?site=https%3A%2F%2Fyour.site%2Fowl&code=K7M2PQRS
```

Write the address with `https://`. The button opens the owl if one is installed, whether it is running or not. Nothing happens on a computer that has no owl, so say next to the button where to get one. The address below does the same while the owl runs. The browser does not ask the person before it opens this address, so the owl asks:

```
http://127.0.0.1:7717/connect#site=https%3A%2F%2Fyour.site%2Fowl&code=K7M2PQRS
```

Or ask the person to type `anyowl link your.site K7M2PQRS`.

Show the first four characters of the code next to the button, in large text. The owl shows the same four before the person allows the connection. If both are the same, the person knows that the request comes from your page, and not from somebody who sent them a link.

```
owl    ▶ { "type": "hello", "protocol": 1, "version": "…", "code": "K7M2PQRS" }
site   ▶ { "type": "who", "app": "Your site", "account": "mei@example.com", "about": "…", "needs": { "web": true } }
           the person sees which account it is, and allows it
owl    ▶ { "type": "agree", "computer": "Mei's laptop" }
site   ▶ { "type": "linked", "token": "…" }
```

Your site makes the token. It must be random and have at least 32 characters. Store only its SHA-256, together with the account it belongs to. After `linked`, the owl closes the connection and connects again with the token.

A code is used up by the `hello` that contains it, whatever happens after that. If a code is wrong, used or expired, send `{ "type": "refused" }` and close the connection. Close the connection after every `refused`. Between `who` and `agree`, the person decides. This can take up to 15 minutes. If the person says no, the owl sends `{ "type": "no" }` and closes the connection. Your page can say so then, instead of waiting. To ask again, it needs a new code.

### 2. Every time

```
owl    ▶ { "type": "hello", "protocol": 1, "version": "…", "token": "…" }
site   ▶ { "type": "welcome" }                    or { "type": "refused" } if you do not know the token
owl    ▶ { "type": "status", "ready": true, "paused": false, "left": 300, "ai": [ … ] }      again whenever it changes
```

Then you can ask. The owl sends each event as it happens.

```
site   ▶ { "type": "ask", "id": "q1", "text": "Say hello" }
owl    ▶ { "type": "start", "id": "q1", "n": 1, … }
owl    ▶ { "type": "text", "id": "q1", "n": 2, "text": "Hel" }
owl    ▶ { "type": "done", "id": "q1", "n": 3, "text": "Hello!", … }
```

| The site sends | |
| --- | --- |
| `ask` | A question. `id` is required. |
| `soon` | A question comes soon. The fields of `ask`, without `id` and `text`: see [Saying that a question comes](#saying-that-a-question-comes). |
| `stop` | `{ "id" }` Stop the question. Its last event is `error` with `stopped`. If the connection is lost at that moment, send `stop` after the next `welcome`. You do not need to ask again before that. A `stop` for a question that never came gets no answer. If the question comes later, it is stopped. |
| `forget` | `{ "id" }` Delete a conversation |
| `ping` | The owl answers with `pong` |
| `bye` | The site disconnects the owl permanently |

The owl can also send `bye`, when the person disconnects the site. Delete its token then. The side that receives `bye` closes the connection. A site that sends `bye` treats the computer as gone at once, without waiting for that. `refused` and `bye` are permanent: the owl does not come back until the person connects again. For a temporary problem, just close the connection.

### When the connection is lost

This will happen: laptops sleep, servers are replaced, and some hosts end every connection after a few minutes. The owl connects again by itself within seconds. After longer problems, it can take up to a minute.

- Keep the questions that have no `done` or `error` yet. After the next `welcome`, ask them again with the same `id` and with `seen`. Everything that was answered in the meantime arrives at once, and the AI is not asked twice.
- If a computer was connected a moment ago, wait at least 75 seconds before you tell people that it is off.
- If none of the person's computers comes back, tell them so in your own words. The code `computer_off` is reserved for you to use in this case.
- The owl sends a WebSocket ping every 25 seconds. If your library does not show you those pings, send `ping` every 25 seconds and check that `pong` comes back. Both sides treat a connection as lost when nothing arrives for 70 seconds.

### Several computers

One account can connect several computers. Ask the one that connected last and is `ready`. A question stays with the computer that you asked. Give it to another computer only if the first one has sent no event for it. A conversation is stored on the computer where it started: ask that computer, or start a new conversation. If no computer is ready, ask the one that connected last anyway. Its error says why it is not ready.

### Rules

- Answer `hello` within ten seconds. Close connections that send anything else as their first message.
- Give a question only to computers of the account that asked it. Accept events only for questions that you gave to this computer.
- A message can have up to 32 MB. Answer a WebSocket `ping`. Do not mask your frames: the owl is the client.
- Use `wss://` only. The owl connects to `ws://` only on the same computer, for development.
- An answer comes from the person's own computer. Treat it like text that the person typed: show it as text, and do not use it to grade, authorize or bill anyone.
- A website never gets folders or commands. It cannot ask for them.

## Versions

`protocol` goes up only when something that apps rely on is changed or removed. New fields and new events can be added at any time: ignore those that you do not know. In `hello`, an owl sends the newest version it supports. It also supports the older versions, so answer in the version that you know.
