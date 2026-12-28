# Link a website in five minutes

Your server offers one WebSocket address. The ai-porter on each person's computer calls it and waits for questions. No port is opened at their home.

## 1. Open the door

<!-- tabs -->
```js Node
import { porterSite } from 'ai-porter/site'

const porter = porterSite({ app: 'Your site', url: 'https://your.site/porter' })
server.on('upgrade', (req, socket, head) => porter.upgrade(req, socket, head) || socket.destroy())
```
```python Python
from ai_porter.site import PorterSite
from starlette.routing import WebSocketRoute

porter = PorterSite(app="Your site", url="https://your.site/porter")
app.router.routes.append(WebSocketRoute("/porter", porter))  # FastAPI, Starlette; porter is a plain ASGI app
```
- [The whole of it, without a package](../../examples/smallest-site/server.js)
<!-- /tabs -->

## 2. Show a button

Make a code for the person who is signed in, and link it:

<!-- tabs -->
```js Node
const { open, check } = await porter.link('mei')     // your name for the account
// <a href="${open}">Use my own AI</a>  Code: <b>${check}</b>
```
```python Python
link = await porter.link("mei")                      # your name for the account
# <a href="{link['open']}">Use my own AI</a>  Code: <b>{link['check']}</b>
```
<!-- /tabs -->

Pressing it opens ai-porter on their computer. It shows the same four letters, whose account it is, and what you would like. Nothing happens where ai-porter is not installed, so say beside the button where to get it.

## 3. Ask

<!-- tabs -->
```js Node
for await (const words of porter.ai('mei').ask('Hello')) res.write(words)
```
```python Python
async for words in porter.ai("mei").stream("Hello"):
    ...
```
<!-- /tabs -->

Try it at once, before you write anything: `ai-porter demo` is a small chat site that comes along, linked in one press.

## A whole site to copy

One small chat, the same in each language, with nothing left out: the button, the stream, stopping, and going on after a broken line.

<!-- tabs -->
- [Node](../../examples/chat-site/server.js)
- [PHP](../../examples/php-site/server.php)
- [C#](../../examples/csharp-site/Program.cs)
- [Java](../../examples/java-site/Server.java)
- [Go](../../examples/go-site/main.go)
<!-- /tabs -->

## Is it right?

`ai-porter check-site https://your.site/porter CODE` plays the part of a computer: it links, breaks the line in the middle of an answer, stops, and unlinks, and says what your site got wrong.

## Where your site runs

The line stays open for hours, so your server has to be a process that lives on: a container, a virtual server, or a host such as Railway, Render or Fly. Functions that end after a few seconds or minutes cannot hold it by themselves. Some hosts cut every connection after some minutes. That is fine: ai-porter calls again within seconds, and no answer is lost.

With several server processes, the line ends in one and the question may come up in another. Give the package a `bus` (Redis' publish and subscribe, for one) and a `store` (your database).

There is no relay to send it through. That keeps everything between you and the person; the price is that a site without a server that can hold a WebSocket cannot be linked today.

## What to be careful with

- An answer comes from the person's own computer. Treat it as something they typed: show it as text, and never grade, allow or bill by it.
- When their computer is off, say so. After 75 seconds the packages give the code `computer_off`.
- A public site should read [what each company writes](ways.md) about its plans.

Next: [the protocol and every message](../../spec/README.md#the-door-of-a-website).
