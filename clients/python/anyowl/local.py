"""For programs on the person's own computer."""

from __future__ import annotations

import hmac
import http.client
import json
import os
import re
import secrets
import subprocess
import sys
import time
import uuid
from pathlib import Path
from typing import Any, Callable, Iterator
from urllib.parse import quote

from .errors import OwlError


class Answer(str):
    """The answer's text, and what is known about it: ai, name, model, model_name, ms, conversation, did, used."""

    ai: str
    name: str
    model: str | None
    model_name: str | None
    ms: int
    conversation: str | None
    did: list
    used: dict | None

    def __new__(cls, event: dict):
        self = super().__new__(cls, event.get("text", ""))
        for k in ("ai", "name", "model", "ms", "conversation", "used"):
            setattr(self, k, event.get(k))
        self.model_name = event.get("modelName")
        self.did = event.get("did", [])
        return self


def _home() -> Path:
    return Path(os.environ.get("ANYOWL_HOME") or Path.home() / ".anyowl")


def _find() -> int | None:
    """The port of the person's own AnyOwl, which proves that it is: another program could stand there and wait for a token."""
    try:
        d = json.loads((_home() / "daemon.json").read_text("utf-8"))
        prove = secrets.token_hex(16)
        c = http.client.HTTPConnection("127.0.0.1", d["port"], timeout=2)
        try:
            c.request("GET", "/v1?prove=" + prove)
            proof = json.loads(c.getresponse().read()).get("proof", "")
        finally:
            c.close()
        if hmac.compare_digest(proof, hmac.new(d["secret"].encode(), prove.encode(), "sha256").hexdigest()):
            return d["port"]
    except (OSError, ValueError, KeyError, AttributeError, http.client.HTTPException):
        pass  # Not running.
    return None


def _brought() -> str | None:
    """The AnyOwl that came along in the package, when the app brought one."""
    exe = Path(__file__).parent / "bin" / ("anyowl.exe" if os.name == "nt" else "anyowl")
    return str(exe) if exe.exists() else None


def _start(exe: str) -> int | None:
    subprocess.run([exe, "start"], check=True, timeout=30, stdout=subprocess.DEVNULL, creationflags=getattr(subprocess, "CREATE_NO_WINDOW", 0))
    for _ in range(50):
        if port := _find():
            return port
        time.sleep(0.1)
    return None


def _token_file(app: str) -> Path:
    name = re.sub(r"[^\w]+", "-", app.lower()).strip("-") or "app"
    base = os.environ.get("APPDATA") if os.name == "nt" else os.environ.get("XDG_CONFIG_HOME")
    return Path(base or Path.home() / ".config") / name / "anyowl.token"


def _keep(at: Path, token: str) -> None:
    at.parent.mkdir(parents=True, exist_ok=True)
    fresh = at.with_suffix(".new")
    with os.fdopen(os.open(fresh, os.O_WRONLY | os.O_CREAT | os.O_TRUNC, 0o600), "w") as f:
        f.write(token)
    os.replace(fresh, at)


def _tell(asked: dict) -> None:
    how = "AnyOwl asks you in your browser whether" if asked["opened"] else 'Open AnyOwl\'s page (run "anyowl page" on this computer) and say whether'
    print(f"{how} {asked['app']} may use your AI. Its code is {asked['check']}.", file=sys.stderr)


def connect(app: str, about: str | None = None, needs: dict | None = None, *, exe: str | None = None, token_file: str | os.PathLike | None = None, on_ask: Callable[[dict], None] = _tell) -> "AI":
    """Connects this program with the person's AnyOwl. The first time the person is asked; after that it goes by itself.

    needs: what you would like beyond words: {"web": True, "folders": [{"path": "/home/me/project", "write": True}], "commands": "ask", "daily": 100, "choose": True, "ais": ["claude", "grok-build"]}. With "choose", ask(ai=..., model=...) decides for that question, among the AIs the person ticked; status() lists them with their models.
        "commandsFor": {"opencode": "yes"} asks for something else for one AI.
    exe: an AnyOwl you bring along, started when none runs.
    on_ask: shows the person the code. Usually it is written to the terminal.
    """
    port = _find()
    if port is None and (own := exe or _brought()):
        port = _start(own)
    if port is None:
        raise OwlError("not_running", "AnyOwl is not running on this computer.", "Start it with: anyowl start. To install it, see https://github.com/limulidae/AnyOwl")
    ai = AI(app, about, port, Path(token_file) if token_file else _token_file(app), on_ask)
    if ai._token:
        try:
            ai.status()
            return ai
        except OwlError as e:
            if e.code != "not_linked":
                raise
            ai._token = None
    ai.needs(needs or {})
    return ai


class AI:
    def __init__(self, app, about, port, at, on_ask):
        self.app, self._about, self._port, self._at, self._on_ask = app, about, port, at, on_ask
        try:
            self._token = at.read_text("utf-8").strip() or None
        except OSError:
            self._token = None
        self._said = -5.0

    def _call(self, method: str, path: str, body: Any = None, stream: bool = False, timeout: float | None = 60):
        c = http.client.HTTPConnection("127.0.0.1", self._port, timeout=timeout)
        head = {}
        if body is not None:
            head["Content-Type"] = "application/json"
        if self._token:
            head["Authorization"] = "Bearer " + self._token
        try:
            c.request(method, path, None if body is None else json.dumps(body).encode(), head)
            r = c.getresponse()
            if stream and r.status == 200:
                return c, r
            raw = r.read()
        except (OSError, http.client.HTTPException) as e:
            c.close()
            raise OwlError("not_running", "AnyOwl does not answer any more.", "Start it again with: anyowl start", str(e)) from e
        c.close()
        v = json.loads(raw) if raw else None
        if r.status >= 400:
            raise OwlError(**(v or {}))
        return v

    def needs(self, needs: dict) -> None:
        """Asks the person for more than was given, and waits for as long as they need."""
        asked = self._call("POST", "/v1/connect", {"app": self.app, "about": self._about or "", "needs": needs})
        self._on_ask({"app": self.app, **asked})
        while True:
            v = self._call("GET", f"/v1/connect/{asked['id']}?wait=25")
            if v["status"] == "yes":
                if v.get("token"):
                    self._token = v["token"]
                    _keep(self._at, self._token)
                return
            if v["status"] == "no":
                raise OwlError("refused", f"You did not allow {self.app} to use your AI.", f"To change this, start {self.app} again.")

    def events(self, text: str, **more) -> Iterator[dict]:
        """Everything that happens on the way to an answer. Leaving the loop early stops the question."""
        self._said = -5.0
        q = {"id": str(uuid.uuid4()), **more, "text": text, "stream": True}
        seen, tries, over = 0, 0, False
        try:
            while True:
                try:
                    # The question goes on when the line breaks. Asked again by its id, it is the same one and gives what has not been seen.
                    c, r = self._call("POST", "/v1/ask", {**q, "seen": seen}, stream=True, timeout=None)
                    try:
                        for line in r:
                            e = json.loads(line)
                            seen = e["n"]
                            if e["type"] in ("done", "error"):
                                over = True
                            if e["type"] == "error":
                                raise OwlError(**e)
                            yield e
                            if over:
                                return
                    finally:
                        c.close()
                except (OSError, ValueError, http.client.HTTPException):
                    pass
                except OwlError as e:
                    if e.code != "not_running":
                        over = True
                        raise
                tries += 1
                if tries > 5:
                    raise OwlError("not_running", "AnyOwl does not answer any more.", "Start it again with: anyowl start")
                time.sleep(0.2 * 2**tries)
        finally:
            if not over and self._token:
                try:
                    self.stop(q["id"])
                except OwlError:
                    pass

    def soon(self, **more) -> None:
        """Say that the person began to write a question, with what you will ask it with, but for the text. The answer then begins sooner.
        Nothing is asked or counted. Call it on every key if you like."""
        if time.monotonic() - self._said < 5:
            return
        self._said = time.monotonic()
        try:
            self._call("POST", "/v1/soon", {k: v for k, v in more.items() if k not in ("text", "images")}, timeout=5)
        except (OwlError, ValueError):
            pass  # It is only a hint: an AnyOwl that does not know it, or does not run, is no reason to fail.

    def ask(self, text: str, **more) -> Any:
        """The whole answer: its text, or the value itself where a `schema` was given."""
        for e in self.events(text, **more):
            pass
        return e["json"] if "json" in e else Answer(e)

    def stream(self, text: str, **more) -> Iterator[str]:
        """The words as they are written."""
        some = False
        for e in self.events(text, **more):
            if e["type"] == "text":
                some = True
                yield e["text"]
            elif e["type"] == "done" and not some and e.get("text"):
                yield e["text"]  # Some AIs give the whole answer at once.

    def talk(self, id: str | None = None, **always) -> "Talk":
        """A conversation: each question knows what was said before. Its `id` finds it again later."""
        return Talk(self, id, always)

    def stop(self, id: str) -> None:
        """Stops a question by its id. Returns when nothing of it runs any more."""
        self._call("DELETE", "/v1/ask/" + quote(id, safe=""))

    def status(self) -> dict:
        """What this app may do, and which AIs can answer it."""
        return self._call("GET", "/v1/status")

    def forget(self, conversation: str) -> None:
        self._call("DELETE", "/v1/conversations/" + quote(conversation, safe=""))

    def unlink(self) -> None:
        """Unlinks this app."""
        self._call("DELETE", "/v1/connection")
        self._token = None
        self._at.unlink(missing_ok=True)


class Talk:
    def __init__(self, ai: AI, id: str | None, always: dict):
        self.id, self._ai, self._always = id, ai, always

    def _more(self, more):
        return {**self._always, **more, **({"after": self.id} if self.id else {"remember": True})}

    def _events(self, text, more):
        try:
            yield from self._ai.events(text, **self._more(more))
        except OwlError as e:
            if e.code == "not_found":  # AnyOwl has forgotten it. The next question begins a new conversation.
                self.id = None
            raise

    def soon(self, **more) -> None:
        """Say that the person began to write. See AI.soon."""
        self._ai.soon(**self._more(more))

    def ask(self, text: str, **more) -> Any:
        for e in self._events(text, more):
            pass
        self.id = e.get("conversation") or self.id
        return e["json"] if "json" in e else Answer(e)

    def stream(self, text: str, **more) -> Iterator[str]:
        some = False
        for e in self._events(text, more):
            if e["type"] == "text":
                some = True
                yield e["text"]
            elif e["type"] == "done":
                self.id = e.get("conversation") or self.id
                if not some:
                    yield e["text"]
