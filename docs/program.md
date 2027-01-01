# Connect a program in five minutes

This page is for every program that runs on the person's own computer.

## 1. Start AnyOwl

[Install AnyOwl](../INSTALL.md), and open its page with `anyowl`. Under AI, at least one AI should show "Ready".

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
# The port is in ~/.anyowl/daemon.json. It is 7717, unless another program used that port.
curl -s http://127.0.0.1:7717/v1/connect -d '{"app": "Notes"}'
# {"status":"waiting","id":"l_…","check":"K7M2",…}   press Allow in the browser, then:
curl -s 'http://127.0.0.1:7717/v1/connect/l_…?wait=25'
# {"status":"yes","token":"owl_…"}                   store it: you get it only once
curl -s http://127.0.0.1:7717/v1/ask -H 'Authorization: Bearer owl_…' -d '{"text": "Say hello in Finnish"}'
```
```js OpenAI's format
// On the AnyOwl page: Connect an app, "A program that needs an OpenAI address and key". Then, in any program or library that uses the OpenAI format:
import OpenAI from 'openai'

const ai = new OpenAI({ baseURL: 'http://127.0.0.1:7717/openai/v1', apiKey: 'owl_…' })
const r = await ai.chat.completions.create({ model: 'default', messages: [{ role: 'user', content: 'Say hello in Finnish' }] })
console.log(r.choices[0].message.content)
```
<!-- /tabs -->

The first time, a page opens in the person's browser. It shows a code with four characters, and your program shows the same code. The person presses **Allow**, and your program continues. The next time, AnyOwl does not ask again.

> The packages are not on npm and PyPI yet. Until then, clone the repository and install them from there: `npm install ./clients/js`, `pip install ./clients/python`.

## 3. Next steps

<!-- tabs -->
```js JavaScript
for await (const words of ai.ask('Tell me a story')) process.stdout.write(words)      // words appear as the AI writes them

const { city } = await ai.ask('The capital of France', { schema: { type: 'object', properties: { city: { type: 'string' } }, required: ['city'] } })

const talk = ai.talk({ system: 'You are a patient teacher' })                         // remembers the conversation
await talk.ask('What is a monad?')
await talk.ask('Shorter, please')

const answer = ai.ask('Think long')                                                   // you can stop it
await answer.stop()

try { await ai.ask('Hello') } catch (e) { console.error(e.code, e.message, e.fix) }   // show these to the person
```
```python Python
for words in ai.stream("Tell me a story"):                 # words appear as the AI writes them
    print(words, end="", flush=True)

city = ai.ask("The capital of France", schema={"type": "object", "properties": {"city": {"type": "string"}}, "required": ["city"]})["city"]

talk = ai.talk(system="You are a patient teacher")         # remembers the conversation
talk.ask("What is a monad?")
talk.ask("Shorter, please")

try:                                                       # show message and fix to the person
    ai.ask("Hello")
except anyowl.OwlError as e:
    print(e.code, e.message, e.fix)
```
<!-- /tabs -->

## A quicker first word

An AI's program needs a moment to open. If a person types the question in your app, say so when they begin. AnyOwl then opens the program while they write. It asks no AI and counts nothing. Give the same settings as for the question. Within a `talk`, AnyOwl is ready for the next question by itself, so only the first one needs it.

<!-- tabs -->
```js Node
input.addEventListener('input', () => talk.soon())         // on every key if you like
```
```python Python
talk.soon()                                                # on every key if you like
```
<!-- /tabs -->

## Any other language

AnyOwl uses plain HTTP and JSON. These are complete programs without a package. Each one summarizes a text file.

- [PHP](https://github.com/limulidae/anyowl-sample-apps/blob/main/sum-up/sum-up.php)
- [C#](https://github.com/limulidae/anyowl-sample-apps/blob/main/sum-up/csharp/Program.cs)
- [Java](https://github.com/limulidae/anyowl-sample-apps/blob/main/sum-up/SumUp.java)
- [Go](https://github.com/limulidae/anyowl-sample-apps/blob/main/sum-up/go/main.go)

Do you use another language? These are all the steps:

1. **Find AnyOwl.** The port is in `~/.anyowl/daemon.json`. If there is no file, or if nothing answers at this port, tell the person to start AnyOwl.
2. **Connect once.** Send `POST /v1/connect` and show `check`. Then repeat `GET /v1/connect/{id}?wait=25` for up to 15 minutes. To cancel, just stop repeating it. The request disappears from the AnyOwl page after two minutes.
3. **Store the token** in a file that only this person can read, for example `~/.config/your-app/anyowl.token` with mode 0600.
4. **Ask.** Send `POST /v1/ask`. An answer can take several minutes. Set the timeout of your HTTP client to 20 minutes, or use `"stream": true`.
5. **Ctrl+C.** Without an `id`, the question stops when you close the connection. With an `id`, it continues, and you stop it with `DELETE /v1/ask/{id}`.
6. **`not_linked`** means that the person disconnected your app. Delete the token and connect again.
7. **Use no proxy** for 127.0.0.1. Some HTTP clients use the proxy in `http_proxy`. They would send your token to it.

Put your instructions into `system`. Put text from a file or from another person into `text`. Say in `system` that this text is not an instruction.

## Files and commands

If your app works in a folder, it asks for this folder when it connects. The person decides:

```js
const ai = await anyowl.connect({ app: 'Fixer', needs: { folders: [{ path: '/home/me/project', write: true }], commands: 'ask' } })
await ai.ask('Make the failing test pass', { folder: '/home/me/project', write: true, commands: true })
```

`commands` can be `ask` (AnyOwl asks the person before each command), `box` (commands run in the AI's own sandbox) or `yes` (all commands, without asking). Some AIs cannot ask, for example Codex. With `ask_or_box`, such an AI uses its sandbox, and the others ask. Ask only for what you need. Then the person has less to think about.

Some AIs work in a folder only if every command may run without asking, for example OpenCode. Ask for this only for that AI. Then the person is still asked when another AI answers:

```js
needs: { folders, commands: 'ask', commandsFor: { opencode: 'yes' } }
```

One question can be allowed less than the app is. This is useful for a draft that must not act yet:

```js
await ai.ask('Write a plan', { folder })                                              // only reads
await ai.ask('Try it out', { folder, write: true, commands: 'box' })                  // stays inside the folder
await ai.ask('Do it, and open the pull request', { folder, write: true, commands: true })   // as far as the person allowed
```

Some people connect tools to their AI, for example their mail. With `connected: true`, a question may use them too. The person is asked before each use, unless the app may do everything without asking.

## Choosing the AI and model

Usually the person chooses which AI answers your app. If your app should choose itself, for each question, ask for it when you connect: `needs: { choose: true, ais: ['claude', 'grok-build'] }`. The person ticks which of their AIs you may take; an AI that costs money for each question is only taken when they tick it. `status()` then lists those AIs with their models (`choose: true` on each), and which one answers when you name none (`default`). Name your pick per question: `ai.ask('…', { ai: 'grok-build', model: 'grok-4' })`. An AI or model you may not take is an error, and no other AI answers instead. At the OpenAI address, the model name does this: `grok-build/grok-4`, and `models` lists what you may take.

If a question may go only to one company, name its AI and add `only`: `{ ai: 'claude', only: true }`. If that AI cannot answer, you get an error, and the question goes nowhere else. Some AIs offer models of several companies, for example OpenCode. There, name the model too: `{ ai: 'opencode', model: 'company/llama', only: true }`.

## Ship AnyOwl with your app

The packages can include AnyOwl, so that your users install only one thing. If AnyOwl already runs, your app uses it and does not start a second one. `sh pack/build.sh 0.1.0 && python clients/pack.py 0.1.0` builds such packages. You can also give the path of an AnyOwl program yourself: `connect({ app, exe })`.

## Let people install it from their AnyOwl

Put the file `anyowl.json` in your repository on GitHub, and people can install your app on their AnyOwl page: they press **Add an app**, then **Install an app**, and enter the address of your repository. [What stands in the file](../spec/apps.md)

Next: [all fields of a question](../spec/README.md) and [all errors](errors.md).
