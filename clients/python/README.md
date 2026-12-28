# AnyOwl for Python

Let your app use the AI that a person already has: their Claude or ChatGPT plan through the companies' own programs, their API key, or an open model on their own computer. You need no key. Each person uses their own AI, and your app gets only the answers.

Python 3.10 or newer. No dependencies.

## A program on the person's computer

```python
import anyowl

ai = anyowl.connect(app="Notes")
print(ai.ask("Say hello in Finnish"))
```

The first time, AnyOwl asks the person in their browser. After that, your program connects without a question.

```python
for words in ai.stream("Tell me a story"):       # words appear as the AI writes them
    print(words, end="", flush=True)

city = ai.ask("The capital of France", schema={"type": "object", "properties": {"city": {"type": "string"}}, "required": ["city"]})["city"]

talk = ai.talk(system="You are a patient teacher")   # remembers the conversation
talk.ask("What is a monad?")
talk.ask("Shorter, please")
```

If your app needs more than text, ask for it once. The person decides: `connect(app="Fixer", needs={"folders": [{"path": "/home/me/project", "write": True}], "commands": "ask"})`, then `ai.ask("Fix the failing test", folder="/home/me/project", write=True, commands=True)`.

## A website

```python
from anyowl.site import OwlSite
from starlette.routing import WebSocketRoute

owl = OwlSite(app="Your site", url="https://your.site/owl")
app.router.routes.append(WebSocketRoute("/owl", owl))  # FastAPI, Starlette; owl is a plain ASGI app

link = await owl.link("mei")                   # use link["open"] for a button, and show link["check"] beside it
text = await owl.ai("mei").ask("Hello")        # mei's AI answers, on mei's computer
```

`OwlSite` keeps connected computers in memory until you give it a `store`. It works in one process until you give it a `bus`. `MemoryStore` and `MemoryBus` show the methods that each of them needs.

## Errors

Every error is an `OwlError`. It has a `code` for your program, and a `message` and a `fix` to show to the person. You find all error codes, and the protocol for any other language, in [spec](https://github.com/limulidae/AnyOwl/tree/main/spec).
