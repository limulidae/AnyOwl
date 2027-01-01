# Connect an app on the phone

Your app runs on the person's phone, and the AI on their computer answers it, from any network. The person needs no account, opens no port, and installs nothing on the phone but your app. For a web app, that is nothing at all.

Phone and computer talk directly to each other. They find each other at a small meeting point, which cannot read anything. No question and no answer goes through a server.

## In a web app

```js
import { connect } from 'anyowl/phone'

const ai = await connect({ app: 'Pocket notes', code, onAsk: ({ computer }) => show(`Press Allow on ${computer}`) })
console.log(await ai.ask('Say hello in Finnish'))
```

`code` is what the person types from the AnyOwl page, or what your app reads from the picture there. They need it once:

1. On the computer, the person opens AnyOwl, presses **Add an app**, then **An app on your phone**.
2. In your app, they scan the picture or type the ten letters.
3. On the computer, they press **Allow**.

After that, call `connect({ app: 'Pocket notes' })` without a code. If no computer is known yet, you get the error `not_linked`. Then ask for a code.

Everything else is as in [a program](program.md): `ask` with words as they come, `stop`, `talk` for a conversation, `schema` for JSON.

```js
ai.computer                       // the name of the computer that answers
ai.connected                      // whether the line is there at this moment
await ai.status()                 // which AIs can answer, and how many questions are left today
ai.computers                      // all computers that this app knows: [{ id, name }]
await ai.add(code)                // one more computer
await ai.use(id)                  // go to another one
await ai.unlink()                 // end the connection for good
```

The line breaks each time the phone sleeps or changes its network. The package builds it again when the person comes back, and an answer goes on where it stopped. You need no code for that.

**Tell the person what is wrong.** Each error has a `message` and a `fix`. The package adds these codes:

| Code | |
| --- | --- |
| `code_wrong` | The code was used already, is older than ten minutes, or has a mistake. |
| `not_linked` | This app knows no computer, or the person removed it there. |
| `refused` | The person did not allow the app. |
| `computer_off` | The computer is off, asleep or offline. |
| `no_way` | The computer was found, but there is [no direct connection](#when-no-direct-connection-is-possible). `where` is `here` if the phone's network is in the way, and `there` if it is the computer's. |
| `meeting_off` | The meeting point does not answer. |
| `offline` | The phone has no internet connection. |

**Where the connection is kept.** The package stores the keys in the browser, in a form that no script can read out. Safari deletes what a website stored if the person does not come back for seven days of using it. An app on the home screen keeps its data. It has a store of its own there, so the person connects it there. Be ready to ask for a new code. If you want to store it elsewhere, pass `keep` with `get` and `set`.

## In a native app

You need a WebRTC library and the cryptography that every phone has. [The whole of it is written down](../spec/phone.md), with an example to check your numbers against.

## Which apps can use it

An app must be made for this. An app from the App Store or Google Play that you did not make cannot use it until its maker adds it. That is also true for apps that let you enter the address of an OpenAI server: they want an address that is open to the internet, and AnyOwl has none. That is what keeps your computer safe.

## What the person sees

Your app is on the AnyOwl page like every other app, with the name of the phone and when it was last there. The person decides how many questions it may ask, pauses it, or removes it. It then loses the connection at once. An app on a phone gets the same answers, and the same tools, as every other app: every tool the AI has is available by default.

## When no direct connection is possible

Most of the time, two networks let phone and computer through to each other. Some do not. This happens in networks of companies, hotels and schools, and when both sides are behind strict routers. Your app then says so within about 12 seconds, and these things help:

- **Change the network of the phone,** from mobile data to Wi-Fi or the other way round. Often that is enough.
- **Use the same Wi-Fi as the computer.** There it works almost always. In a guest network it may not, because those keep devices apart.
- **Switch on IPv6** in the router at home, if it has it. Then no router needs to translate addresses.
- **Use a relay of your own.** This is a TURN server. It passes on what it cannot read. Services offer one, or you run [coturn](https://github.com/coturn/coturn). On the AnyOwl page, open **Settings**, then **Advanced**, then **Relay for difficult networks**. Enter its address, user name and password. Phones learn it from the computer by themselves. AnyOwl offers no relay, because everything would have to go through it.

## A meeting point of your own

The meeting point sees the internet addresses of phone and computer, and that they look for each other. It sees no names, no questions and no answers, and it stores nothing. If you want to run it yourself, [it is one small file](https://github.com/limulidae/AnyOwl/blob/main/meet/worker.js) for the free plan of Cloudflare:

```sh
node meet/build.mjs
npx wrangler deploy --config meet/wrangler.jsonc
```

Then enter its address on the AnyOwl page, under **Settings**, **Advanced**, **Meeting point for phones**. New phones use it, and those that are connected stay with the one they know.
