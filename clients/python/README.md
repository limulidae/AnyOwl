# ai-porter for Python

Let your app be answered by the AI its person already has: their Claude or ChatGPT plan through the companies' own programs, their API key, or an open model on their own computer. You need no key, and they lend you their AI and nothing else.

Python 3.10 or newer. No dependencies.

## A program on the person's computer

```python
import ai_porter

ai = ai_porter.connect(app="Notes")
print(ai.ask("Say hello in Finnish"))
```

The first time, the person is asked in their browser. After that it goes by itself.

```python
for words in ai.stream("Tell me a story"):       # as they are written
    print(words, end="", flush=True)

city = ai.ask("The capital of France", schema={"type": "object", "properties": {"city": {"type": "string"}}, "required": ["city"]})["city"]

talk = ai.talk(system="You are a patient teacher")   # remembers what was said
talk.ask("What is a monad?")
talk.ask("Shorter, please")
```

What needs more than words is asked for once, and the person decides: `connect(app="Fixer", needs={"folders": [{"path": "/home/me/project", "write": True}], "commands": "ask"})`, then `ai.ask("Fix the failing test", folder="/home/me/project", write=True, commands=True)`.

## A website

```python
from ai_porter.site import PorterSite
from starlette.routing import WebSocketRoute

porter = PorterSite(app="Your site", url="https://your.site/porter")
app.router.routes.append(WebSocketRoute("/porter", porter))  # FastAPI, Starlette; porter is a plain ASGI app

link = await porter.link("mei")                   # link["open"] for a button; show link["check"] beside it
text = await porter.ai("mei").ask("Hello")        # answered at mei's home, by mei's AI
```

`PorterSite` keeps links in memory until you give it a `store`, and works in one process until you give it a `bus`: `MemoryStore` and `MemoryBus` show the shape of each.

## When something goes wrong

Every error is a `PorterError` with a `code` for your program, and a `message` and a `fix` to show to people. All codes, and the protocol underneath for any other language: [spec](https://github.com/limulidae/ai-porter/tree/main/spec).
