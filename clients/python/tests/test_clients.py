"""Both halves of the package against a real AnyOwl, with a stand-in for the AI. Needs Go, and pip install uvicorn websockets.

    python -m unittest discover -s tests
"""

import asyncio
import hashlib
import json
import os
import re
import subprocess
import sys
import tempfile
import threading
import time
import unittest
import urllib.request
from pathlib import Path

sys.path.insert(0, str(Path(__file__).parents[1]))
import anyowl  # noqa: E402
from anyowl import OwlError  # noqa: E402
from anyowl.site import MemoryBus, MemoryStore, OwlSite  # noqa: E402

ROOT, REPO = Path(tempfile.mkdtemp(prefix="owl-py-")), Path(__file__).parents[3]
EXE = str(ROOT / ("anyowl.exe" if os.name == "nt" else "anyowl"))
os.environ.update(ANYOWL_HOME=str(ROOT / "home"), ANYOWL_NO_BROWSER="1", XDG_CONFIG_HOME=str(ROOT / "config"), APPDATA=str(ROOT / "config"))


class Person:
    """The person's half: what the page does when they press the button."""

    def __init__(self):
        port = json.loads((ROOT / "home" / "daemon.json").read_text())["port"]
        self.base, self.key = f"http://127.0.0.1:{port}", ""
        ticket = re.search(r"ticket=([^&\s]+)", subprocess.run([EXE, "page"], capture_output=True, text=True, check=True).stdout)[1]
        with urllib.request.urlopen(urllib.request.Request(self.base + "/ui/enter", json.dumps({"ticket": ticket}).encode())) as r:
            self.key = json.loads(r.read())["key"]

    def call(self, method, path, body=None):
        q = urllib.request.Request(self.base + path, None if body is None else json.dumps(body).encode(), {"X-Page-Key": self.key}, method=method)
        with urllib.request.urlopen(q) as r:
            raw = r.read()
            return json.loads(raw) if raw else None

    def answer(self, yes=True):
        while not (links := self.call("GET", "/ui/state?rev=-1")["links"]):
            time.sleep(0.05)
        self.call("POST", "/ui/links/" + links[0]["id"], {"yes": yes, "rights": {"most": 100}} if yes else {"yes": False})
        return links[0]


def setUpModule():
    global standin
    subprocess.run(["go", "build", "-o", EXE, "."], cwd=REPO, check=True)
    subprocess.run(["go", "build", "-o", str(ROOT / "standin.exe"), "./test/standin"], cwd=REPO, check=True)
    standin = subprocess.Popen([str(ROOT / "standin.exe"), "127.0.0.1:9795"])
    (ROOT / "home").mkdir()
    (ROOT / "home" / "state.json").write_text(json.dumps({"ais": {"ollama": {"address": "http://127.0.0.1:9795/v1"}}, "apps": [], "paths": []}))


def tearDownModule():
    subprocess.run([EXE, "stop"])
    standin.kill()


def linked(app, yes=True, **more):
    """Connects while the person answers on the side."""
    asked, out = [], []

    def go():
        try:
            out.append(anyowl.connect(app, exe=EXE, on_ask=asked.append, **more))
        except OwlError as e:
            out.append(e)

    t = threading.Thread(target=go)
    t.start()
    while not asked and t.is_alive():
        time.sleep(0.05)
    seen = Person().answer(yes)
    t.join()
    assert seen["check"] == asked[0]["check"]
    return out[0]


class Program(unittest.TestCase):
    def test_all(self):
        with self.assertRaises(OwlError) as e:
            anyowl.connect("Notes")
        self.assertEqual(e.exception.code, "not_running")
        ai = linked("Notes", needs={"web": True})
        said = ai.ask("Hi <<say Hello, Mei.>>")
        self.assertEqual((said, said.ai, said.used), ("Hello, Mei.", "ollama", {"in": 90, "out": 10}))
        words = list(ai.stream("<<say one two three four>>"))
        self.assertGreater(len(words), 2)
        self.assertEqual("".join(words), "one two three four")
        self.assertEqual(ai.ask('<<say {"a": [1, 2]} >>', schema={"type": "object"}), {"a": [1, 2]})
        talk = ai.talk(system="Be kind")
        left = ai.status()["left"]
        talk.soon()
        ai.soon(ai="ollama")
        self.assertEqual(ai.status()["left"], left)
        talk.ask("I am Mei <<say Hi.>>")
        self.assertEqual("".join(talk.stream("Who am I? <<say Mei.>>")), "Mei.")
        self.assertTrue(talk.id.startswith("c_"))
        old = ai.talk("c_forgotten")
        with self.assertRaises(OwlError) as e:
            old.ask("x")
        self.assertEqual((e.exception.code, old.ask("<<say Here again.>>")), ("not_found", "Here again."))
        with self.assertRaises(OwlError) as e:
            ai.ask("x", web=True)
        self.assertEqual(e.exception.code, "not_allowed")
        self.assertTrue(e.exception.fix)
        # Leaving the loop stops the question.
        began = time.monotonic()
        for _ in ai.stream("<<wait 20>> <<say abcdefgh>>"):
            break
        self.assertLess(time.monotonic() - began, 5)
        # Known the second time: nobody is asked.
        self.assertEqual(anyowl.connect("Notes", on_ask=lambda _: self.fail("asked twice")).status()["app"], "Notes")
        if os.name != "nt":
            self.assertEqual((ROOT / "config" / "notes" / "anyowl.token").stat().st_mode & 0o777, 0o600)
        ai.unlink()
        with self.assertRaises(OwlError) as e:
            ai.ask("x")
        self.assertEqual(e.exception.code, "not_linked")
        self.assertEqual(linked("Nosy", yes=False).code, "refused")


class FarBus:
    """What several servers share, with the time that takes."""

    delay = 0.1

    def __init__(self, shared):
        self.shared = shared

    async def publish(self, channel, text):
        asyncio.get_running_loop().call_later(0.005, self.shared.publish, channel, text)

    async def subscribe(self, channel, f):
        await asyncio.sleep(0.001)
        return self.shared.subscribe(channel, f)


class Site(unittest.IsolatedAsyncioTestCase):
    async def asyncSetUp(self):
        await asyncio.to_thread(subprocess.run, [EXE, "start"], check=True)
        self.person = await asyncio.to_thread(Person)

    async def serve(self, sites, port):
        import uvicorn

        self.at = 0

        async def app(scope, receive, send):
            await sites[self.at](scope, receive, send)

        self.server = uvicorn.Server(uvicorn.Config(app, port=port, log_level="error", lifespan="off"))
        self.running = asyncio.create_task(self.server.serve())
        while not self.server.started:
            await asyncio.sleep(0.02)

    def drop(self):
        for c in list(self.server.server_state.connections):
            c.transport.close()

    async def link(self, site, account):
        code = await site.link(account, name=account + "@example.com")
        await asyncio.to_thread(self.person.call, "POST", "/ui/knock", {"site": code["site"], "code": code["code"]})
        seen = await asyncio.to_thread(self.person.answer)
        self.assertEqual((seen["account"], seen["check"]), (account + "@example.com", code["check"]))
        while not (await site.status(account))["ready"]:
            await asyncio.sleep(0.05)

    async def test_one(self):
        site = OwlSite("Tea house", "http://localhost:9880/owl")
        await self.serve([site], 9880)
        self.assertFalse((await site.status("mei"))["linked"])
        await self.link(site, "mei")
        ai = site.ai("mei")
        await ai.soon()
        self.assertEqual(await ai.ask("<<say Green or black?>>"), "Green or black?")
        with self.assertRaises(OwlError) as e:
            await ai.ask("x", folder="/tmp")
        self.assertEqual(e.exception.code, "not_allowed")
        # The line breaks in the middle; every word comes once.
        asyncio.get_running_loop().call_later(0.7, self.drop)
        self.assertEqual("".join([w async for w in ai.stream("<<wait 2>><<say 0123456789abcdefghij>>")]), "0123456789abcdefghij")
        # A stop reaches the computer although its line is down at that moment, and from a server that knows nothing but the name.
        for by_name in (False, True):
            events = ai.events("<<wait 30>> <<say never>>", id=f"late-{by_name}")
            await anext(events)
            self.drop()
            await (site.stop("mei", "late-True") if by_name else events.aclose())
            for _ in range(300):  # After several breaks AnyOwl waits some seconds before it connects again.
                if not (await asyncio.to_thread(self.person.call, "GET", "/ui/state?rev=-1"))["going"]:
                    break
                await asyncio.sleep(0.05)
            else:
                self.fail("it still runs")
            await events.aclose()
        with self.assertRaises(OwlError) as e:
            await site.ai("tom").ask("x")
        self.assertEqual(e.exception.code, "not_linked")
        store = MemoryStore()
        await store.put_token("t", {"account": "tom", "computer": "off", "since": 1})
        with self.assertRaises(OwlError) as e:
            await OwlSite("x", site.url, patience=0.2, store=store).ai("tom").ask("x")
        self.assertEqual(e.exception.code, "computer_off")
        await site.unlink("mei")
        await asyncio.sleep(0.3)
        self.assertFalse((await site.status("mei"))["linked"])
        self.server.should_exit = True
        await self.running

    async def test_no_and_one_of_several(self):
        for n in (1, 2):
            store, shared = MemoryStore(), MemoryBus()
            sites = [OwlSite("Tea house", f"http://localhost:{9882 + n}/owl", store=store, bus=FarBus(shared) if n > 1 else shared) for _ in range(n)]
            a, b = sites[0], sites[-1]
            await self.serve(sites, 9882 + n)

            async def until(f):
                for _ in range(100):
                    if f(s := await b.status("ida")):
                        return s
                    await asyncio.sleep(0.02)
                self.fail(s)

            code = await a.link("ida")
            await asyncio.to_thread(self.person.call, "POST", "/ui/knock", {"site": code["site"], "code": code["code"]})
            await until(lambda s: s["asking"] and not s["refused"] and not s["linked"])
            asked = (await asyncio.to_thread(self.person.call, "GET", "/ui/state?rev=-1"))["links"][0]
            await asyncio.to_thread(self.person.call, "POST", "/ui/links/" + asked["id"], {"yes": False})
            await until(lambda s: s["refused"] and not s["asking"])
            await b.link("ida")
            await until(lambda s: not s["refused"])
            await self.link(a, "ida")
            await self.link(a, "ida")
            s = await until(lambda s: len(s["computers"]) == 2 and all(c["on"] and c["name"] for c in s["computers"]))
            await b.unlink("ida", s["computers"][0]["id"])
            await until(lambda s: len(s["computers"]) == 1 and s["computers"][0]["on"])
            await a.unlink("ida")
            await until(lambda s: not s["linked"])
            self.server.should_exit = True
            await self.running

    async def test_unlinked_while_it_calls(self):
        store = MemoryStore()
        site = OwlSite("Tea house", "http://localhost/owl", store=store)
        await store.put_token(hashlib.sha256(b"two").hexdigest(), {"account": "mei", "computer": "c", "since": 1})
        look, said = store.get_token, []

        async def unlinked_meanwhile(digest):
            link = await look(digest)
            store.get_token = look
            await site.unlink("mei")
            return link

        async def send(text):
            said.append(json.loads(text)["type"])

        async def receive():
            return json.dumps({"type": "hello", "token": "two"}) if not said else await asyncio.sleep(60)

        store.get_token = unlinked_meanwhile
        await asyncio.wait_for(site.serve(send, receive), 5)
        self.assertEqual(said, ["refused"])

    async def test_several_servers(self):
        store, shared = MemoryStore(), MemoryBus()
        a, b = (OwlSite("Tea house", "http://localhost:9881/owl", store=store, bus=FarBus(shared)) for _ in "ab")
        await self.serve([a, b], 9881)
        await self.link(a, "tom")
        self.assertEqual(await b.ai("tom").ask("<<say From the other one.>>"), "From the other one.")

        def move():
            self.at = 1
            self.drop()

        asyncio.get_running_loop().call_later(0.7, move)
        self.assertEqual("".join([w async for w in b.ai("tom").stream("<<wait 2>><<say 0123456789abcdefghij>>")]), "0123456789abcdefghij")
        self.server.should_exit = True
        await self.running


if __name__ == "__main__":
    unittest.main()
