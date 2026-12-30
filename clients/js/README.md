# AnyOwl for JavaScript

Let your app use the AI that a person already has: their Claude or ChatGPT plan through the companies' own programs, their API key, or an open model on their own computer. You need no key. Each person uses their own AI, and your app gets only the answers.

Node 20 or newer. No dependencies.

## A program on the person's computer

```js
import anyowl from 'anyowl'

const ai = await anyowl.connect({ app: 'Notes' })
console.log(await ai.ask('Say hello in Finnish'))
```

The first time, AnyOwl asks the person in their browser. After that, your program connects without a question.

```js
for await (const words of ai.ask('Tell me a story')) process.stdout.write(words)   // words appear as the AI writes them

const { city } = await ai.ask('The capital of France', { schema: { type: 'object', properties: { city: { type: 'string' } }, required: ['city'] } })

const talk = ai.talk({ system: 'You are a patient teacher' })                      // remembers the conversation
await talk.ask('What is a monad?')
await talk.ask('Shorter, please')

const answer = ai.ask('Think long')
await answer.stop()
```

If your app needs more than text, ask for it once. The person decides: `connect({ app: 'Fixer', needs: { folders: [{ path: '/home/me/project', write: true }], commands: 'ask' } })`, then `ai.ask('Fix the failing test', { folder: '/home/me/project', write: true, commands: true })`.

## A website

```js
import { owlSite } from 'anyowl/site'

const owl = owlSite({ app: 'Your site', url: 'https://your.site/owl' })
server.on('upgrade', (req, socket, head) => owl.upgrade(req, socket, head) || socket.destroy())

const { open, check } = await owl.link('mei')       // use `open` for a button, and show `check` beside it
const text = await owl.ai('mei').ask('Hello')       // mei's AI answers, on mei's computer
```

`owlSite` keeps connected computers in memory until you give it a `store`. It works in one process until you give it a `bus`. `site.d.ts` describes what each of them needs. There is a [complete website](https://github.com/limulidae/anyowl-sample-apps/blob/main/small-talk-site/node/server.js) to copy.

## An app on the phone

```js
import { connect } from 'anyowl/phone'               // in a web page

const ai = await connect({ app: 'Pocket notes', code, onAsk: ({ computer }) => show(`Press Allow on ${computer}`) })
await ai.ask('Hello')                                // the AI on the computer at home answers, from any network
```

The person gets `code` from their AnyOwl page, once. There is no server between phone and computer. [More about it](../../docs/phone.md).

## Errors

Every error is an `OwlError`. It has a `code` for your program, and a `message` and a `fix` to show to the person.

```js
try { await ai.ask('Hello') } catch (e) { if (e.code === 'daily_limit') show(`${e.message} ${e.fix}`) }
```

You find all error codes, and the protocol for any other language, in [spec](../../spec).
