# The owl protocol, version 1

One way for any app to be answered by the AI its person already has. This folder is the whole of it: it can be read, and implemented on either side, without the code of AnyOwl.

- `README.md`: this text
- `http.openapi.json`: the local door, for generators
- `messages.schema.json`: every message and event, as JSON Schema
- `errors.json`: every error, what it means and what to do
- `cases/`: conversations that every implementation must get right

There are two sides. The **owl** is a program on a person's computer. It runs their AIs and holds each app to what the person allowed. The **app** asks. It never learns which account, key or login is behind an answer.

There are two doors, and one way to ask.

```
A program on the same computer          A website

  app ──── HTTP ────▶ owl             site ◀──── WebSocket ──── owl
     127.0.0.1:7717                       wss://your.site/owl
```

A program calls the owl. For a website it is the other way round: the site has one WebSocket address, and the owl on the person's computer connects out to it. No port is opened at home, and nothing stands in between.

## Asking

A question is the same JSON at both doors.

| Field | | |
| --- | --- | --- |
| `text` | string | What is asked. The only field that must be there. |
| `id` | string | Your own name for the question: letters, digits and `. : _ -`, up to 80. Asked again with the same `id`, it is the same question and is answered once. Needed over a WebSocket. Without one over HTTP, hanging up stops the question. |
| `system` | string | Who the AI is and what it is to do. Keep instructions here and other people's words in `text`. |
| `schema` | object | A JSON Schema. The answer is then one JSON value that fits it, in `json`; one that does not fit is an error, `ai_failed`. |
| `images` | list | `{"type": "image/png", "data": "<base64>"}` |
| `web` | bool | It may search the web. Needs that right. |
| `remember` | bool | Keep this as a conversation. The answer brings its `conversation`. Beside `after` it changes nothing. |
| `after` | string | Go on with that conversation. The answer brings the same name again. |
| `folder` | string | Work in this folder: whole path, on the owl's computer. Needs that right. Never open to websites. |
| `write` | bool | It may change files in the folder. |
| `commands` | bool | It may run commands, as far as the person allowed: after asking them, inside a sandbox, or freely. |
| `effort` | string | `low`, `medium` or `high`. A wish; an AI that has no such setting does not follow it. |
| `ai`, `model` | string | A wish for one AI, or one model of it. The person's own choice comes first, and an AI that costs money for each question is never taken on a wish. Better left out: ask for what you need, not for a brand. |
| `minutes` | number | How long it may take, 1 to 240. Usually 20. Time spent waiting for the person does not count. |
| `title` | string | What the person sees in their list. Without it, the beginning of `text`. |
| `private` | bool | Keep the words out of the person's log. The question is still listed. |
| `lang` | string | The language of error messages: `en` or `zh-TW`. |
| `seen` | number | When asking again after a broken line: the `n` of the last event that arrived. |

## Being answered

What happens is told in events. Each has the question's `id` and a number `n` that goes up by one. The last is always `done` or `error`.

| `type` | |
| --- | --- |
| `start` | `ai`, `name` and `model` that took the question |
| `text` | The next words, in `text`. Some AIs only give the whole answer at once: `can.stream` says which. |
| `doing` | It did something in the folder or on the web: `what`, `ok` |
| `waiting` | The person is being asked for something: `what` |
| `moving` | The first AI's allowance is used up before it said a word, and the person has allowed another to take over: `ai`, `name` |
| `done` | `text`, and `json` where a schema was given; `ai`, `name`, `model`, `ms`; `conversation`; `did`, the list of what it did, each with `tool`, `what` and `ok`; `used`, the tokens it took (`in`, `out`), where the AI says so |
| `error` | `code`, `message`, `fix` and sometimes `said`, what exactly was wrong. The words of an AI's company are told to programs on the same computer only: they may name an account. One that was refused before it began has `n` 0. |

`message` says what happened and `fix` what to do next, both in words for the person who uses the app. Programs go by `code`; all codes are in `errors.json`.

Words that came as `text` events are a first sight of the answer. What counts is the `text` of `done`: it is the whole answer again, without spaces at its ends. Show one or the other, not both.

An answer is kept for 20 minutes. A question goes on when the line breaks; to end it, stop it. Only one asked over HTTP without an `id` ends when you hang up. Ask again with the same `id` and `seen`, and you get the rest. Only when the owl itself was started anew is the question asked anew, and then `n` begins at 1 again; so take a `done` or an `error` whatever its `n`.

## What an AI can do

Ask before you ask: `status` lists the AIs this app may be answered by, in their order. The first that is `ready` answers. A website is told only of those that are ready; a program on the same computer of the others that are there, too.

```json
{ "id": "claude", "name": "Claude Code", "way": "subscription", "ready": true,
  "can": { "stream": true, "images": true, "web": false, "continue": true },
  "models": [ { "id": "opus", "name": "Opus" } ] }
```

Something the AI cannot do is refused with `cannot`. It is never left out in silence.

## The local door

Plain HTTP at `http://127.0.0.1`, on the port that stands in `daemon.json` in the folder `.anyowl` of the person's home (or the folder that `ANYOWL_HOME` names): `{"port": 7717, "secret": "…"}`. The file is there while the owl runs and goes when it stops. No file, or nobody at that port: it is not running; say so, and do not try other ports. Usually the port is 7717.

`GET /v1` answers `{"name": "anyowl", "version", "protocol"}` to anyone. With `?prove=<something random>` it adds `proof`, the HMAC-SHA256 of that text under `secret`, in hexadecimal. Only the person's own owl can say it: check it before you send a token on a computer that several people use.

Whatever goes wrong is answered with one JSON object like an `error` event, also where you asked for a stream. 401 with `not_linked` means that the token is no good any more: connect again.

Requests that come from a web page (with an `Origin`) are refused.

### 1. Connect, once

```
POST /v1/connect
{ "app": "Notes", "about": "Sums up your notes", "needs": { "web": true } }

202 { "status": "waiting", "id": "l_…", "check": "K7M2", "opened": true, "open": "http://127.0.0.1:7717/" }
```

The owl opens its page in the person's browser. Show them `check`: the page shows the same four letters. When `opened` is false the computer has no screen; tell them to open the owl's page themselves, at `open`. Then wait:

```
GET /v1/connect/l_…?wait=25

200 { "status": "waiting" }        ask again
200 { "status": "yes", "token": "owl_…" }
200 { "status": "no" }
```

A wish to be linked is kept for 15 minutes, and for 2 when nobody asks about it any more. Asking about one that is gone gives `not_found`.

The token is given once. Keep it where only this person can read it, and send it with everything else: `Authorization: Bearer owl_…`.

`needs` is what you would like. The person may give less; `status` says what they gave.

| `needs` | |
| --- | --- |
| `web` | Search the web |
| `folders` | `[{ "path": "/home/me/project", "write": true }]` |
| `commands` | `ask`, `box` (inside a sandbox) or `yes` |
| `daily` | How many questions a day |

To ask for more later, connect again with the token.

### 2. Ask

```
POST /v1/ask
{ "text": "Say hello" }

200 { "type": "done", "id": "q_…", "text": "Hello!", "ai": "claude", … }
```

With `"stream": true` the answer is one event to a line (`application/x-ndjson`), as they happen.

| | |
| --- | --- |
| `GET /v1/status` | `ready`, `paused`, `left` (questions left today), `rights` (with `share`, the percent of the plan this app may use, and `tokens`, how many a day, where the person set them), `ai` |
| `GET /v1/ask/{id}?stream=1&seen=4` | A question asked before |
| `DELETE /v1/ask/{id}` | Stop it. Answers when nothing of it runs any more. A stop that arrives before its question holds too. |
| `POST /v1/stop` | Stop all of this app's questions |
| `DELETE /v1/conversations/{id}` | Forget a conversation |
| `DELETE /v1/connection` | Unlink this app |

### The door for programs that speak OpenAI's format

Set the base address to `http://127.0.0.1:7717/openai/v1` and the key to the app's token. The person can make such a key on their page. `chat/completions` (also streamed) and `models` are there. The model `default` leaves the choice to the person; `claude` or `claude/opus` is a wish. Tools and functions are refused with `cannot`.

## The door of a website

One WebSocket address, `/owl` unless you say otherwise. Each message is one JSON object with a `type`. The owl speaks first.

The least a site needs is this. `line` is a connection, `say` sends one object as JSON, and the three maps stand for your database.

```js
line.on('message', data => {
  const m = JSON.parse(data)
  if (m.code) {                                    // The first time, with the code your page showed.
    account = codes.get(m.code)
    codes.delete(m.code)
    say(account ? { type: 'who', app: 'My site', account } : { type: 'refused' })
  } else if (m.type === 'agree') {                 // The person said yes.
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

It runs as it is in `examples/smallest-site`. A real one also keeps what it knows when it restarts, and goes on after a broken line; the rest of this part says how.

### 1. Link, once

Make a code for the person who is signed in to your site: at least 8 letters and digits, good once, for ten minutes. Then show a button to

```
anyowl://link?site=https%3A%2F%2Fyour.site%2Fowl&code=K7M2PQRS
```

Write the address with `https://`. It opens the owl wherever one is installed, running or not. Nothing happens on a computer that has none, so say beside it where to get one. This address does the same while the owl runs. The browser does not ask first, so the owl does:

```
http://127.0.0.1:7717/connect#site=https%3A%2F%2Fyour.site%2Fowl&code=K7M2PQRS
```

or have them type `anyowl link your.site K7M2PQRS`.

Show the first four characters of the code beside the button, large. The owl shows the same four before the person says yes: seen on both sides, it is your page that asked and not somebody who sent them a link.

```
owl    ▶ { "type": "hello", "protocol": 1, "version": "…", "code": "K7M2PQRS" }
site   ▶ { "type": "who", "app": "Your site", "account": "mei@example.com", "about": "…", "needs": { "web": true } }
           the person sees whose account it is, and says yes
owl    ▶ { "type": "agree", "computer": "Mei's laptop" }
site   ▶ { "type": "linked", "token": "…" }
```

The token is yours to make: random, at least 32 characters. Keep only its SHA-256, with the account it belongs to. The owl hangs up after `linked` and calls again with it.

A code is used up by the `hello` that brings it, whatever comes after. One that is wrong, used or old gets `{ "type": "refused" }`, and you close the line; so it is after every `refused`. Between `who` and `agree` the person thinks, for up to 15 minutes. One who says no simply hangs up.

### 2. Every time

```
owl    ▶ { "type": "hello", "protocol": 1, "version": "…", "token": "…" }
site   ▶ { "type": "welcome" }                    or { "type": "refused" } when you do not know the token
owl    ▶ { "type": "status", "ready": true, "paused": false, "left": 300, "ai": [ … ] }      again whenever it changes
```

Then ask. Everything is told as it happens.

```
site   ▶ { "type": "ask", "id": "q1", "text": "Say hello" }
owl    ▶ { "type": "start", "id": "q1", "n": 1, … }
owl    ▶ { "type": "text", "id": "q1", "n": 2, "text": "Hel" }
owl    ▶ { "type": "done", "id": "q1", "n": 3, "text": "Hello!", … }
```

| Site says | |
| --- | --- |
| `ask` | A question; `id` is needed |
| `stop` | `{ "id" }` Stop it. Its last event is `error` with `stopped`. When the line is broken just then, say it after the next `welcome`; there is no need to ask again first. One for a question that never came is not answered, and holds if it comes. |
| `forget` | `{ "id" }` Forget a conversation |
| `ping` | Answered with `pong` |
| `bye` | Unlinked, for good |

The owl may say `bye` too, when the person unlinks the site; drop its token. Whoever hears `bye` closes the line. `refused` and `bye` are for good: the owl does not come back until the person links again. For a passing trouble just close the line.

### When the line breaks

It will: laptops sleep, servers are replaced, some hosts end every connection after minutes. The owl comes back by itself within seconds, up to a minute after longer troubles.

- Keep questions that have no `done` or `error` yet. After the next `welcome`, ask them again with the same `id` and with `seen`. What was answered meanwhile arrives at once, and nothing is asked of the AI twice.
- Wait at least 75 seconds for a computer that was here a moment ago before you tell people that it is off.
- When none of their computers comes back, tell people so in words of your own; as a code, `computer_off` is left to you.
- The owl sends a WebSocket ping every 25 seconds. Where your library hides those from you, send `ping` as often and count the `pong`. A line on which nothing arrives for 70 seconds counts as broken, on both sides.

### Several computers

One account may link several. Ask the one that connected last and is `ready`. A question stays with the computer it was asked of; give it to another only when the first has sent no event for it. A conversation lives on the computer it began on: ask that one, or begin anew. When none is ready, ask the one that connected last all the same; its error says why.

### Rules

- Answer `hello` within ten seconds, and close lines that say anything else first.
- Give a question only to computers of the account that asked it, and take events only for questions that this computer was asked.
- A message may have up to 32 MB. Answer a WebSocket `ping`, and mask nothing: the owl is the client.
- `wss://` only. `ws://` is dialled to the same computer alone, for development.
- An answer comes from the person's own computer. Take it for what they could have typed themselves: show it as text, and grade, allow or bill nobody by it.
- A website is never given folders or commands. It cannot ask for them.

## Versions

`protocol` is raised only when something an app relies on changes or goes. New fields and new events may come at any time: pass over those you do not know. A owl says in `hello` the newest version it speaks, and goes on speaking the older ones: answer in the one you know.
