"""For the server of a website: the door that the AnyOwls of its people call at. Nobody's computer is called from here.

    from anyowl.site import OwlSite
    from starlette.routing import WebSocketRoute

    owl = OwlSite(app="Your site", url="https://your.site/owl")
    app.router.routes.append(WebSocketRoute("/owl", owl))  # FastAPI, Starlette; owl is a plain ASGI app

    link = await owl.link("mei")               # a code and the address of a button, for the person signed in as mei
    text = await owl.ai("mei").ask("Hello")    # answered by mei's own AI

The protocol is written down in spec/README.md, "The door of a website".

A server may be many processes: the line to a person's computer ends in one, and the question may come up in another. So the two
never meet but over a `bus`. In one process that is a dict of functions; between several it is Redis or whatever they share.
"""

from __future__ import annotations

import asyncio
import contextlib
import hashlib
import inspect
import json
import secrets
import time
import uuid
from typing import Any, AsyncIterator, Awaitable, Callable
from urllib.parse import quote

from .errors import OwlError
from .local import Answer

__all__ = ["MemoryBus", "MemoryStore", "OwlError", "OwlSite", "SiteAI"]

_LETTERS = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"  # None that is taken for another.


def _digest(s: str) -> str:
    return hashlib.sha256(s.encode()).hexdigest()


async def _settled(v):
    return await v if inspect.isawaitable(v) else v


class MemoryStore:
    """Keeps codes and links in memory: to try it out, and as the shape of a store of your own. Only digests get here."""

    def __init__(self):
        self._codes, self._tokens = {}, {}

    async def put_code(self, digest: str, link: dict) -> None:
        self._codes[digest] = link

    async def take_code(self, digest: str) -> dict | None:
        """Gives it and forgets it, in one step: a code is good once."""
        return self._codes.pop(digest, None)

    async def put_token(self, digest: str, link: dict) -> None:
        self._tokens[digest] = link

    async def get_token(self, digest: str) -> dict | None:
        return self._tokens.get(digest)

    async def drop_token(self, digest: str) -> None:
        self._tokens.pop(digest, None)

    async def list_tokens(self, account: str) -> list[dict]:
        return [{"digest": d, **t} for d, t in self._tokens.items() if t["account"] == account]


class MemoryBus:
    """The bus of a server that is one process."""

    delay = 0.0  # How long, in seconds, the others have to answer.

    def __init__(self):
        self._all: dict[str, list] = {}

    def publish(self, channel: str, text: str) -> None:
        for f in list(self._all.get(channel, ())):
            f(text)

    def subscribe(self, channel: str, f: Callable[[str], None]) -> Callable[[], None]:
        self._all.setdefault(channel, []).append(f)

        def off():
            with contextlib.suppress(KeyError, ValueError):
                self._all[channel].remove(f)
                if not self._all[channel]:
                    del self._all[channel]

        return off


class OwlSite:
    def __init__(self, app: str, url: str, about: str | None = None, needs: dict | None = None, store=None, bus=None, patience: float = 75):
        self.app, self.url, self.about, self.needs, self.patience = app, url, about, needs, patience
        self.store, self.bus = store or MemoryStore(), bus or MemoryBus()
        self.delay = getattr(self.bus, "delay", 0.3)
        self._later: set[asyncio.Task] = set()
        self._asked: dict[str, "_Asked"] = {}

    async def _tell(self, channel: str, v: dict) -> None:
        await _settled(self.bus.publish("owl:" + channel, json.dumps(v)))

    async def _listen(self, channel: str, f: Callable[[dict], None]) -> Callable[[], Awaitable[None]]:
        off = await _settled(self.bus.subscribe("owl:" + channel, lambda text: f(json.loads(text))))

        async def end():
            await _settled(off())

        return end

    async def __call__(self, scope, receive, send) -> None:
        """An ASGI app of its own: mount it at the path of `url`."""
        if scope["type"] == "http":
            await send({"type": "http.response.start", "status": 426, "headers": [(b"content-type", b"text/plain")]})
            await send({"type": "http.response.body", "body": b"AnyOwl calls here, over a WebSocket."})
            return
        if scope["type"] != "websocket" or (await receive())["type"] != "websocket.connect":
            return
        await send({"type": "websocket.accept"})

        async def hear() -> str | None:
            m = await receive()
            return m.get("text") if m["type"] == "websocket.receive" else None

        async def say(text: str) -> None:
            await send({"type": "websocket.send", "text": text})

        with contextlib.suppress(Exception):
            await self.serve(say, hear)
        with contextlib.suppress(Exception):
            await send({"type": "websocket.close", "code": 1000})

    async def serve(self, send: Callable[[str], Awaitable[None]], receive: Callable[[], Awaitable[str | None]]) -> None:
        """One line, from hello to its end, for a WebSocket of any library. `receive` gives None when the line is closed."""

        async def hear(within: float) -> dict | None:
            text = await asyncio.wait_for(receive(), within)
            return None if text is None else json.loads(text)

        async def say(v: dict) -> None:
            await send(json.dumps(v))

        m = await hear(10)
        if not m or m.get("type") != "hello":
            return
        if m.get("code"):
            link = await self.store.take_code(_digest(str(m["code"]).upper()))
            if not link or link["until"] < time.time():
                return await say({"type": "refused"})
            who = {"type": "who", "app": self.app, "account": link.get("name") or link["account"]}
            await say({**who, **{k: v for k, v in (("about", self.about), ("needs", self.needs)) if v}})
            await self._ask(link["account"], "asking")
            m = None
            try:
                m = await hear(16 * 60)
            finally:
                if m and m.get("type") == "no":
                    await self._ask(link["account"], "no")
                elif (a := self._asked.get(link["account"])) and a.state == "asking":
                    await a.end()
            if m and m.get("type") == "agree":
                token = secrets.token_urlsafe(32)
                await self.store.put_token(_digest(token), {"account": link["account"], "computer": str(m.get("computer", ""))[:100], "since": time.time()})
                await self._tell("new:" + link["account"], {"linked": True})
                await say({"type": "linked", "token": token})
            return
        key = _digest(str(m.get("token", "")))
        link = await self.store.get_token(key)
        if not link:
            return await say({"type": "refused"})
        account, since, status = link["account"], f"{time.time_ns()}-{secrets.token_hex(4)}", None
        loop, out = asyncio.get_running_loop(), asyncio.Queue()

        async def here(gone: bool = False):
            if status or gone:
                await self._tell("at:" + account, {"key": key, "computer": link.get("computer"), "since": since, "status": None if gone else status})

        def to_me(m):
            loop.call_soon_threadsafe(out.put_nowait, m)

        def who(_):
            loop.call_soon_threadsafe(lambda: asyncio.ensure_future(here()))

        offs = [await self._listen("to:" + key, to_me), await self._listen("who:" + account, who)]

        async def write():
            while True:
                m = await out.get()
                await say(m)
                if m["type"] == "bye":
                    return

        writer = None
        try:
            if not await self.store.get_token(key):  # Unlinked just before we listened: then nobody told this line.
                return await say({"type": "refused"})
            await say({"type": "welcome"})
            writer = asyncio.ensure_future(write())
            while True:
                text = asyncio.ensure_future(receive())
                await asyncio.wait({text, writer}, return_when=asyncio.FIRST_COMPLETED)
                if not text.done():
                    text.cancel()
                    return
                if (t := text.result()) is None:
                    return
                m = json.loads(t)
                if m.get("type") == "status":
                    status = m
                    await here()
                elif m.get("type") == "bye":
                    return await self.store.drop_token(key)
                elif isinstance(m.get("id"), str):
                    await self._tell("from:" + m["id"], {**m, "key": key})
        finally:
            if writer:
                writer.cancel()
            for off in offs:
                await off()
            await here(gone=True)

    async def _ask(self, account: str, state: str) -> None:
        if old := self._asked.get(account):
            await old.end()
        self._asked[account] = a = _Asked(self, account, state)
        await a.begin()

    async def link(self, account: str, name: str | None = None) -> dict:
        """A code for the person who is signed in, good once and for ten minutes. `name` is how they know their account."""
        code = "".join(secrets.choice(_LETTERS) for _ in range(10))
        await self.store.put_code(_digest(code), {"account": account, "name": name, "until": time.time() + 600})
        await self._tell("new:" + account, {})
        to = f"site={quote(self.url, safe='')}&code={code}"
        return {"code": code, "check": code[:4], "site": self.url, "open": "anyowl://link?" + to, "open_running": "http://127.0.0.1:7717/connect#" + to}

    async def status(self, account: str) -> dict:
        """Whether the person linked a computer, and what the one that would answer says of itself: `linked`, `on` (it is connected now),
        `ready` (it can answer), `paused` (the person paused it), `computer` (its name), `ai` (what can answer, with `can`), `left` (questions left today),
        `asking` (AnyOwl is asking the person at this moment), `refused` (they did not allow the connection; a new link() clears this) and `computers`
        (all of them, each with `id`, `name`, `since`, `on`, `ready` and `paused`)."""
        last: dict = {}
        off = await self._listen("asked:" + account, lambda a: last.update(a) if a["at"] >= last.get("at", 0) else None)
        try:
            return await self._status(account, last)
        finally:
            await off()

    async def _status(self, account: str, last: dict) -> dict:
        kept = await self.store.list_tokens(account)
        async with _Follow(self, account) as f:
            end = time.monotonic() + self.delay
            while not (f.now() and f.now()["status"]["ready"] and len(f.all()) >= len(kept)) and (left := end - time.monotonic()) > 0:
                await f.news(left)
            await asyncio.sleep(0)
            here, said = f.now(), {v["key"]: v["status"] for v in f.all()}
        s = here["status"] if here else {}
        computers = [{"id": k["digest"], "name": k.get("computer"), "since": k.get("since"), "on": k["digest"] in said, "ready": bool(said.get(k["digest"], {}).get("ready")), "paused": bool(said.get(k["digest"], {}).get("paused"))} for k in kept]
        return {"asking": last.get("state") == "asking", "refused": last.get("state") == "no", "computers": computers, "linked": bool(here or kept), "on": bool(here), "ready": bool(s.get("ready")), "paused": bool(s.get("paused")), "computer": here and here["computer"], "ai": s.get("ai", []), "left": s.get("left", 0)}

    def ai(self, account: str) -> "SiteAI":
        """The person's own AI."""
        return SiteAI(self, account)

    async def stop(self, account: str, id: str) -> None:
        """Stops a question by the `id` it was asked with, from anywhere: another request, or after this server was started anew."""
        self._stop_later(account, id, None)

    def _stop_later(self, account: str, id: str, key: str | None) -> None:
        self._keep(SiteAI(self, account)._stop(id, key))

    def _keep(self, work) -> None:
        task = asyncio.ensure_future(work)
        self._later.add(task)
        task.add_done_callback(self._later.discard)

    async def unlink(self, account: str, computer: str | None = None) -> None:
        """Forgets all of a person's computers, or the one with this `id` from status()."""
        for t in await self.store.list_tokens(account):
            if computer is not None and t["digest"] != computer:
                continue
            await self.store.drop_token(t["digest"])
            await self._tell("to:" + t["digest"], {"type": "bye"})


class _Asked:
    """Somebody who is being asked by their AnyOwl, or said no. The server that held the line knows it, and answers for it when one asks who is here."""

    def __init__(self, site: OwlSite, account: str, state: str):
        self._site, self._account, self.state, self._at, self._offs, self._late = site, account, state, time.time(), [], None

    async def begin(self) -> None:
        loop = asyncio.get_running_loop()

        def soon(f):
            loop.call_soon_threadsafe(lambda: self._site._keep(f()))

        self._offs = [
            await self._site._listen("who:" + self._account, lambda _: soon(self._tell)),
            await self._site._listen("new:" + self._account, lambda m: soon(self.end) if m.get("linked") or self.state == "no" else None),
        ]
        self._late = loop.call_later(15 * 60, lambda: self._site._keep(self.end()))
        await self._tell()

    async def _tell(self) -> None:
        if self._site._asked.get(self._account) is self:
            await self._site._tell("asked:" + self._account, {"state": self.state, "at": self._at})

    async def end(self) -> None:
        if self._site._asked.get(self._account) is self:
            del self._site._asked[self._account]
        if self._late:
            self._late.cancel()
        offs, self._offs = self._offs, []
        for off in offs:
            await off()


class _Follow:
    """Follows which of a person's computers are here."""

    def __init__(self, site: OwlSite, account: str):
        self._site, self._account, self._all, self._news = site, account, {}, asyncio.Event()

    async def __aenter__(self):
        loop = asyncio.get_running_loop()
        self._off = await self._site._listen("at:" + self._account, lambda v: loop.call_soon_threadsafe(self._at, v))
        await self._site._tell("who:" + self._account, {})
        # What is asked within one process is answered in the turns that follow.
        for _ in range(4):
            await asyncio.sleep(0)
        return self

    async def __aexit__(self, *_):
        await self._off()

    def _at(self, v):
        if v["status"]:
            self._all[v["key"]] = v
        elif self._all.get(v["key"], {}).get("since") == v["since"]:  # Not a line that came after it.
            del self._all[v["key"]]
        self._news.set()

    def all(self, key: str | None = None) -> list[dict]:
        return [v for v in self._all.values() if key in (None, v["key"])]

    def now(self, key: str | None = None) -> dict | None:
        some = self.all(key)
        return max(some, key=lambda v: (bool(v["status"].get("ready")), v["since"]), default=None)

    async def news(self, within: float) -> None:
        with contextlib.suppress(asyncio.TimeoutError):
            await asyncio.wait_for(self._news.wait(), within)
        self._news.clear()


class SiteAI:
    def __init__(self, site: OwlSite, account: str):
        self._site, self._account = site, account

    async def events(self, text: str, **more) -> AsyncIterator[dict]:
        """Everything that happens on the way to an answer. Leaving the loop early stops the question."""
        site, q = self._site, {"id": str(uuid.uuid4()), **more, "text": text}
        loop, got, to, seen, over = asyncio.get_running_loop(), asyncio.Queue(), None, 0, False

        def come(e):
            nonlocal seen
            if to and e.pop("key") == to["key"] and (e.get("n", seen + 1) > seen or e["type"] in ("done", "error")):  # The end counts, whatever its number.
                seen = e.get("n", seen)
                got.put_nowait(e)

        off = await site._listen("from:" + q["id"], lambda e: loop.call_soon_threadsafe(come, e))
        try:
            async with _Follow(site, self._account) as f:
                began = lost = time.monotonic()
                if not f.now():
                    await f.news(max(0.05, site.delay))
                    if not f.now() and not await site.store.list_tokens(self._account):
                        raise OwlError("not_linked", "Your AnyOwl is not connected to this website.", "Connect it first.")
                while True:
                    # Asked of one computer, it stays with that one; when its line comes back, it goes on from what was seen.
                    here = f.now(to and to["key"])
                    if here and here["since"] != (to and to["since"]) and (to or here["status"].get("ready") or time.monotonic() - began >= site.delay):
                        to = here
                        await site._tell("to:" + here["key"], {**q, "type": "ask", "seen": seen})
                    if here:
                        lost = time.monotonic()
                    elif time.monotonic() - lost > site.patience:
                        raise OwlError("computer_off", "Your computer is not connected.", "Turn it on, and check that AnyOwl is running there.")
                    try:
                        e = await asyncio.wait_for(got.get(), 0.25)
                    except asyncio.TimeoutError:
                        continue
                    if e["type"] in ("done", "error"):
                        over = True
                    if e["type"] == "error":
                        raise OwlError(**e)
                    yield e
                    if over:
                        return
        finally:
            await off()
            if not over:
                site._stop_later(self._account, q["id"], to and to["key"])

    async def _stop(self, id: str, key: str | None) -> None:
        # It is told again when its line comes back, until the question is over. Without a key it may be any of the person's computers.
        told, end, over = set(), time.monotonic() + self._site.patience, []
        off = await self._site._listen("from:" + id, lambda e: over.append(e) if e["type"] in ("done", "error") else None)
        try:
            async with _Follow(self._site, self._account) as f:
                while not over and time.monotonic() < end:
                    for here in f.all(key):
                        if here["since"] not in told:
                            told.add(here["since"])
                            await self._site._tell("to:" + here["key"], {"type": "stop", "id": id})
                            end = min(end, time.monotonic() + 10)  # It heard it, or its line broke just then and is back before that.
                    await f.news(0.5)
        finally:
            await off()

    async def soon(self, **more) -> None:
        """Say that the person began to write a question, with what you will ask it with, but for the text. The answer then begins sooner.
        Nothing is asked or counted."""
        async with _Follow(self._site, self._account) as f:
            if not f.now():
                await f.news(max(0.05, self._site.delay))
            here = f.now()
            if here and here["status"].get("ready"):
                await self._site._tell("to:" + here["key"], {**{k: v for k, v in more.items() if k not in ("text", "images")}, "type": "soon"})

    async def ask(self, text: str, **more) -> Any:
        """The whole answer: its text, or the value itself where a `schema` was given."""
        e: dict = {}
        async for e in self.events(text, **more):
            pass
        return e["json"] if "json" in e else Answer(e)

    async def stream(self, text: str, **more) -> AsyncIterator[str]:
        """The words as they are written."""
        some = False
        async with contextlib.aclosing(self.events(text, **more)) as events:
            async for e in events:
                if e["type"] == "text":
                    some = True
                    yield e["text"]
                elif e["type"] == "done" and not some and e.get("text"):
                    yield e["text"]
