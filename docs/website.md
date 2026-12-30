# Connect a website in five minutes

Your server offers one WebSocket address. AnyOwl on each person's computer connects to it and waits for questions. The person does not have to open a port at home.

> **Is your website for everyone? Decide first which AIs it may use.** Anthropic does not allow developers to route requests through their users' plans, and OpenAI recommends API keys for automation. API keys and open models have no such limit. [What each company says, and when we read it](ways.md)

## 1. Add the WebSocket address

<!-- tabs -->
```js Node
import { owlSite } from 'anyowl/site'

const owl = owlSite({ app: 'Your site', url: 'https://your.site/owl' })
server.on('upgrade', (req, socket, head) => owl.upgrade(req, socket, head) || socket.destroy())
```
```python Python
from anyowl.site import OwlSite
from starlette.routing import WebSocketRoute

owl = OwlSite(app="Your site", url="https://your.site/owl")
app.router.routes.append(WebSocketRoute("/owl", owl))  # FastAPI, Starlette; owl is a plain ASGI app
```
<!-- /tabs -->

Without a package, [this is the least that a server needs](https://github.com/limulidae/anyowl-sample-apps/blob/main/smallest-site/server.js).

## 2. Show a button

Create a code for the person who is signed in, and show it with a button:

<!-- tabs -->
```js Node
const { open, check } = await owl.link('mei')     // the account name on your website
// <a href="${open}">Use my own AI</a>  Code: <b>${check}</b>
```
```python Python
link = await owl.link("mei")                      # the account name on your website
# <a href="{link['open']}">Use my own AI</a>  Code: <b>{link['check']}</b>
```
<!-- /tabs -->

The button opens AnyOwl on the person's computer. AnyOwl shows the same four characters, the account, and the permissions you ask for.

If AnyOwl is not installed, nothing happens. So put **Get AnyOwl** next to the button. It downloads the right file for the person's computer. The person opens the file, comes back to your page, and presses your button again:

```js
import { getAnyOwl } from 'anyowl/get'            // in the page of your website
get.href = getAnyOwl()                            // AnyOwl-x64.msi, AnyOwl-Mac.zip, or the page for Linux; empty on a phone
```

The file is always the newest one, and the code stays valid for ten minutes. If installing took longer, make a new one. [The small chat](https://github.com/limulidae/anyowl-sample-apps/blob/main/small-talk-site/page/chat.js) shows how to do this without a package. It also notices when nothing opened.

## 3. Ask

<!-- tabs -->
```js Node
for await (const words of owl.ai('mei').ask('Hello')) res.write(words)
```
```python Python
async for words in owl.ai("mei").stream("Hello"):
    ...
```
<!-- /tabs -->

When a person begins to type, tell your server, and call `owl.ai('mei').soon()`, in Python `await owl.ai("mei").soon()`. Give it the same settings as the question. Then the AI's program is already open when the question comes, and the first word is there sooner. No AI is asked, and nothing is counted.

## 4. Show if the person's computer is ready

`status` tells you what to show: the button, the chat, or "your computer is off". If you ask while the computer is off, the question waits for 75 seconds and then fails with `computer_off`.

<!-- tabs -->
```js Node
const s = await owl.status('mei')
const show = s.asking ? 'look at AnyOwl' : s.refused ? 'button, and: you said no' : !s.linked ? 'button' : !s.on ? 'your computer is off' : s.paused ? 'you paused AnyOwl' : !s.ready ? 'no AI is ready' : 'chat'
```
```python Python
s = await owl.status("mei")
show = "look at AnyOwl" if s["asking"] else "button, and: you said no" if s["refused"] else "button" if not s["linked"] else "your computer is off" if not s["on"] else "you paused AnyOwl" if s["paused"] else "no AI is ready" if not s["ready"] else "chat"
```
<!-- /tabs -->

You can see this before you write any code: run one of the websites below on your computer and connect it.

## A complete website to copy

This is one small chat, the same in each language. It is complete: the button, the stream, stopping, and continuing after the connection breaks.

- [Node](https://github.com/limulidae/anyowl-sample-apps/blob/main/small-talk-site/node/server.js)
- [Python](https://github.com/limulidae/anyowl-sample-apps/blob/main/small-talk-site/python/server.py)
- [PHP](https://github.com/limulidae/anyowl-sample-apps/blob/main/small-talk-site/php/server.php)
- [C#](https://github.com/limulidae/anyowl-sample-apps/blob/main/small-talk-site/csharp/Program.cs)
- [Java](https://github.com/limulidae/anyowl-sample-apps/blob/main/small-talk-site/java/Server.java)
- [Go](https://github.com/limulidae/anyowl-sample-apps/blob/main/small-talk-site/go/main.go)

## Before you go live

- **Store the connections.** Without a `store`, your website forgets all connected computers when your server restarts. A store is six small functions on two tables. The Python website above has an SQL store that you can copy. Save the digests that the store receives, never a token.
- **Restart during an answer.** After a restart, the package does not know the open questions any more. If an answer must survive a restart, save the question with your own `id`. When the server runs again, ask the question again with the same `id` within 20 minutes. AnyOwl gives the same answer and does not ask the AI twice.
- **Stop.** In Node, call `answer.stop()`. In Python, leave the loop or cancel its task. From another request, or after a restart, call `owl.stop(account, id)`.
- **Another computer.** If the person's computer has been disconnected for some time, keep the button easy to find. They may not have the old computer any more.
- **No.** If the person does not allow the connection, `status` says `refused`. Create a new code then: a code works only once.
- **Several computers.** `status` lists them in `computers`, each with a name and whether it is on.
- **Disconnect.** `owl.unlink(account)` disconnects all computers of a person. `owl.unlink(account, id)` disconnects one, with its `id` from `computers`.
- **Python:** `pip install uvicorn` alone does not support WebSocket. Install `websockets` too.

## Test your website

`anyowl check-site https://your.site/owl CODE` acts as a person's computer. It connects, breaks the connection in the middle of an answer, stops, and disconnects. Then it shows what your website did wrong. When it tells you to, ask a question on your website. A command can do this for you. The command must ask as the person and print the answer:

```sh
anyowl check-site http://127.0.0.1:8000/owl CODE --ask "curl -sN -b session=… http://127.0.0.1:8000/ask -d 'Hello'"
```

To test stopping, `check-site` interrupts this command, like Ctrl+C. If your website uses a separate request to stop, give a command for it with `--stop`.

## Where your site runs

The WebSocket stays open for hours. So your server must be a process that keeps running: a container, a virtual server, or a host such as Railway, Render or Fly. Functions that end after a few seconds or minutes cannot keep the WebSocket open by themselves. Some hosts close every connection after some minutes. That is not a problem: AnyOwl connects again within seconds, and no answer is lost.

If you have several server processes, one process has the WebSocket, but the question may start in another. In this case, give the package a `bus` (for example Redis publish/subscribe) and a `store` (your database).

There is no relay. So everything stays between you and the person. The disadvantage: today you cannot connect a website that has no server that can keep a WebSocket open.

## What to be careful with

- An answer comes from the person's own computer. Treat it like text that the person typed. Show it as text. Never use it to decide grades, permissions or payments.
- If the person's computer is off, tell them. The packages return the code `computer_off` after 75 seconds. If the person never connected a computer, they return `not_linked` at once.

Next: [the protocol and all messages](../spec/README.md#the-door-of-a-website).
