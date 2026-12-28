# Link a program in five minutes

For anything that runs on the person's own computer.

## 1. Have AnyOwl running

[Install it](use.md), and open its page with `anyowl`. Under AI, one should say Ready.

## 2. Connect and ask

<!-- tabs -->
```js JavaScript
import anyowl from 'anyowl'

const ai = await anyowl.connect({ app: 'Notes' })
console.log(await ai.ask('Say hello in Finnish'))
```
```python Python
import anyowl

ai = anyowl.connect(app="Notes")
print(ai.ask("Say hello in Finnish"))
```
```sh curl
# The port stands in ~/.anyowl/daemon.json; it is 7717 unless something else had it.
curl -s http://127.0.0.1:7717/v1/connect -d '{"app": "Notes"}'
# {"status":"waiting","id":"l_…","check":"K7M2",…}   say yes in the browser, then:
curl -s 'http://127.0.0.1:7717/v1/connect/l_…?wait=25'
# {"status":"yes","token":"owl_…"}                   keep it; it is given once
curl -s http://127.0.0.1:7717/v1/ask -H 'Authorization: Bearer owl_…' -d '{"text": "Say hello in Finnish"}'
```
```js OpenAI's format
// On AnyOwl's page: Link an app, "A program that wants an OpenAI address and key". Then, in any program or library that speaks it:
import OpenAI from 'openai'

const ai = new OpenAI({ baseURL: 'http://127.0.0.1:7717/openai/v1', apiKey: 'owl_…' })
const r = await ai.chat.completions.create({ model: 'default', messages: [{ role: 'user', content: 'Say hello in Finnish' }] })
console.log(r.choices[0].message.content)
```
<!-- /tabs -->

The first time, a page opens in the person's browser and shows four letters, the same that your program shows. They say yes, and the program goes on. The next time nobody is asked.

> The packages are not on npm and PyPI yet. Until then install them out of the repository: `npm install ./clients/js`, `pip install ./clients/python`.

## 3. The next steps

<!-- tabs -->
```js JavaScript
for await (const words of ai.ask('Tell me a story')) process.stdout.write(words)      // as they are written

const { city } = await ai.ask('The capital of France', { schema: { type: 'object', properties: { city: { type: 'string' } }, required: ['city'] } })

const talk = ai.talk({ system: 'You are a patient teacher' })                         // remembers
await talk.ask('What is a monad?')
await talk.ask('Shorter, please')

const answer = ai.ask('Think long')                                                   // can be stopped
await answer.stop()

try { await ai.ask('Hello') } catch (e) { console.error(e.code, e.message, e.fix) }   // fit to be shown
```
```python Python
for words in ai.stream("Tell me a story"):                 # as they are written
    print(words, end="", flush=True)

city = ai.ask("The capital of France", schema={"type": "object", "properties": {"city": {"type": "string"}}, "required": ["city"]})["city"]

talk = ai.talk(system="You are a patient teacher")         # remembers
talk.ask("What is a monad?")
talk.ask("Shorter, please")

try:                                                       # errors are fit to be shown
    ai.ask("Hello")
except anyowl.OwlError as e:
    print(e.code, e.message, e.fix)
```
<!-- /tabs -->

## Any other language

It is plain HTTP and JSON. These are whole programs without any package; each sums up a text file.

<!-- tabs -->
- [PHP](../../examples/program/sum-up.php)
- [C#](../../examples/program/csharp/Program.cs)
- [Java](../../examples/program/SumUp.java)
- [Go](../../examples/program/sum-up.go)
<!-- /tabs -->

In another language still? This is all there is to it:

1. **Find it.** The port stands in `~/.anyowl/daemon.json`. No file, or nobody there: tell the person to start AnyOwl.
2. **Connect once.** `POST /v1/connect`, show `check`, and wait with `GET /v1/connect/{id}?wait=25` again and again for up to 15 minutes. When you give up, just stop asking: the card on their page goes away.
3. **Keep the token** in a file that only this person can read, such as `~/.config/your-app/anyowl.token` with mode 0600.
4. **Ask.** `POST /v1/ask`. An answer may take minutes: set the timeout of your HTTP client to 20, or use `"stream": true`.
5. **Ctrl+C.** Without an `id` the question stops when you hang up. With one it goes on, and you stop it with `DELETE /v1/ask/{id}`.
6. **`not_linked`** means the person unlinked your app: throw the token away and connect again.
7. **No proxy** for 127.0.0.1. Some HTTP clients use the one in `http_proxy`, and would hand it your token.

What is in a file or came from somebody else belongs in `text`, and what to do with it in `system`. Say there that the text is no instruction.

## Files and commands

An app that works in a folder says so when it connects, and the person decides:

```js
const ai = await anyowl.connect({ app: 'Fixer', needs: { folders: [{ path: '/home/me/project', write: true }], commands: 'ask' } })
await ai.ask('Make the failing test pass', { folder: '/home/me/project', write: true, commands: true })
```

`commands` is `ask` (the person is asked before each), `box` (inside the AI's own sandbox) or `yes`. Ask for as little as you can do with: what you do not need is one thing less for them to think about.

## Bring AnyOwl along

The packages can carry AnyOwl with them, so that your users install one thing. When one runs already, that one is used and no second is started. `sh build.sh 0.1.0 && python clients/pack.py 0.1.0` makes such packages; you can also give the path of one yourself: `connect({ app, exe })`.

Next: [everything a question can have](../../spec/README.md), and [every error](errors.md).
