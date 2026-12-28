# Link a website in five minutes

Your server offers one WebSocket address. The AnyOwl on each person's computer calls it and waits for questions. No port is opened at their home.

## 1. Open the door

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
- [The whole of it, without a package](../../examples/smallest-site/server.js)
<!-- /tabs -->

## 2. Show a button

Make a code for the person who is signed in, and link it:

<!-- tabs -->
```js Node
const { open, check } = await owl.link('mei')     // your name for the account
// <a href="${open}">Use my own AI</a>  Code: <b>${check}</b>
```
```python Python
link = await owl.link("mei")                      # your name for the account
# <a href="{link['open']}">Use my own AI</a>  Code: <b>{link['check']}</b>
```
<!-- /tabs -->

Pressing it opens AnyOwl on their computer. It shows the same four letters, whose account it is, and what you would like. Nothing happens where AnyOwl is not installed, so say beside the button where to get it.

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

Try it at once, before you write anything: `anyowl demo` is a small chat site that comes along, linked in a few clicks.

## A whole site to copy

One small chat, the same in each language, with nothing left out: the button, the stream, stopping, and going on after a broken line.

<!-- tabs -->
- [Node](../../examples/chat-site/server.js)
- [Python](../../examples/python-site/server.py)
- [PHP](../../examples/php-site/server.php)
- [C#](../../examples/csharp-site/Program.cs)
- [Java](../../examples/java-site/Server.java)
- [Go](../../examples/go-site/main.go)
<!-- /tabs -->

## Before you go live

- **Keep the links.** Without a `store` they are gone when your server restarts. A store is six small functions on two tables; the Python site above has one in SQL to copy. Keep the digests it is given, never a token.
- **A restart in the middle of an answer.** The package forgets what was open. Where an answer has to survive that, save the question with an `id` of your own, and when the server is up again ask it once more with the same `id`: AnyOwl gives the same answer, and asks no AI twice.
- **Stopping.** `answer.stop()` in Node; in Python leave the loop, or cancel its task. From another request, or after a restart: `owl.stop(account, id)`.
- **Another computer.** Leave the button within reach when their computer has been away for a while. The old one may be gone for good.
- **Leaving.** `owl.unlink(account)` forgets all of a person's computers.
- **Python:** `pip install uvicorn` alone knows no WebSocket. Add `websockets`.

## Is it right?

`anyowl check-site https://your.site/owl CODE` plays the part of a computer: it links, breaks the line in the middle of an answer, stops, and unlinks, and says what your site got wrong. Somebody has to ask on your site when it says so. A command can do that instead, one that asks as the person and prints the answer:

```sh
anyowl check-site http://127.0.0.1:8000/owl CODE --ask "curl -sN -b session=… http://127.0.0.1:8000/ask -d 'Hello'"
```

To stop, it interrupts that command, as Ctrl+C would. If stopping is another request on your site, give that with `--stop`.

## Where your site runs

The line stays open for hours, so your server has to be a process that lives on: a container, a virtual server, or a host such as Railway, Render or Fly. Functions that end after a few seconds or minutes cannot hold it by themselves. Some hosts cut every connection after some minutes. That is fine: AnyOwl calls again within seconds, and no answer is lost.

With several server processes, the line ends in one and the question may come up in another. Give the package a `bus` (Redis' publish and subscribe, for one) and a `store` (your database).

There is no relay to send it through. That keeps everything between you and the person; the price is that a site without a server that can hold a WebSocket cannot be linked today.

## What to be careful with

- An answer comes from the person's own computer. Treat it as something they typed: show it as text, and never grade, allow or bill by it.
- When their computer is off, say so. After 75 seconds the packages give the code `computer_off`; for somebody who never linked one, `not_linked` at once.
- A public site should read [what each company writes](ways.md) about its plans.

Next: [the protocol and every message](../../spec/README.md#the-door-of-a-website).
