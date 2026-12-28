# ai-porter for JavaScript

Let your app be answered by the AI its person already has: their Claude or ChatGPT plan through the companies' own programs, their API key, or an open model on their own computer. You need no key, and they lend you their AI and nothing else.

Node 20 or newer. No dependencies.

## A program on the person's computer

```js
import porter from 'ai-porter'

const ai = await porter.connect({ app: 'Notes' })
console.log(await ai.ask('Say hello in Finnish'))
```

The first time, the person is asked in their browser. After that it goes by itself.

```js
for await (const words of ai.ask('Tell me a story')) process.stdout.write(words)   // as they are written

const { city } = await ai.ask('The capital of France', { schema: { type: 'object', properties: { city: { type: 'string' } }, required: ['city'] } })

const talk = ai.talk({ system: 'You are a patient teacher' })                      // remembers what was said
await talk.ask('What is a monad?')
await talk.ask('Shorter, please')

const answer = ai.ask('Think long')
await answer.stop()
```

What needs more than words is asked for once, and the person decides: `connect({ app: 'Fixer', needs: { folders: [{ path: '/home/me/project', write: true }], commands: 'ask' } })`, then `ai.ask('Fix the failing test', { folder: '/home/me/project', write: true, commands: true })`.

## A website

```js
import { porterSite } from 'ai-porter/site'

const porter = porterSite({ app: 'Your site', url: 'https://your.site/porter' })
server.on('upgrade', (req, socket, head) => porter.upgrade(req, socket, head) || socket.destroy())

const { open, check } = await porter.link('mei')       // for a button; show `check` beside it
const text = await porter.ai('mei').ask('Hello')       // answered at mei's home, by mei's AI
```

`porterSite` keeps links in memory until you give it a `store`, and works in one process until you give it a `bus`; `site.d.ts` says what each needs. A whole site is in [examples/chat-site](../../examples/chat-site).

## When something goes wrong

Every error is a `PorterError` with a `code` for your program, and a `message` and a `fix` to show to people.

```js
try { await ai.ask('Hello') } catch (e) { if (e.code === 'daily_limit') show(`${e.message} ${e.fix}`) }
```

All codes, and the protocol underneath for any other language: [spec](../../spec).
