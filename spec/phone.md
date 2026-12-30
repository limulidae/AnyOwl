# An app on the person's phone

This is how an app on a phone reaches the owl on the person's computer, from any network. Read it if you write an app without the [package for browsers](../docs/phone.md), for example in Swift or Kotlin. The questions and answers are the same as [on every other way](README.md#asking).

Phone and computer talk directly, over a WebRTC data channel. They only need a **meeting point** to find each other. The phone leaves one sealed letter there, and the computer answers with another one. The meeting point cannot read the letters. If it changes or replaces one, the other side notices. After that, nothing goes through it.

```
phone ── POST letter ──▶ meeting point ◀── WebSocket ── owl
phone ◀──── answer ───── meeting point

phone ◀════════════ WebRTC data channel ═══════════▶ owl
```

`phone.json` beside this file has one example of everything that is computed here, with keys as hexadecimal digits. `opensRoom` is the secret of the room, and `reply` the sealed `answer`. Your app must get the same values.

## Keys

Phone and owl share a secret of 32 bytes, the **seed**. Everything else follows from it. All text is UTF-8, and `base64url` has no padding.

| | |
| --- | --- |
| `name` | HKDF-SHA-256 of the seed, no salt, info `anyowl name`, 16 bytes, as base64url |
| the key to the computer | HKDF-SHA-256 of the seed, no salt, info `anyowl to computer`, 32 bytes |
| the key to the phone | HKDF-SHA-256 of the seed, no salt, info `anyowl to phone`, 32 bytes |

**The first time**, the seed follows from the code that the owl shows. The code has ten letters and digits. Turn small letters into large ones and drop everything else, such as the hyphen. The seed is then PBKDF2-HMAC-SHA-256 of the code, with the salt `anyowl phone 1`, 600,000 rounds and 32 bytes.

The code also names the room. Take HKDF-SHA-256 of the seed, no salt, info `anyowl room`, 32 bytes, as base64url. That is the secret of the room. The **room** is the SHA-256 of this text as base64url, cut to the first 22 characters.

**Every time after that**, use the seed and the room that the owl gave you in `linked`.

The picture that the owl shows holds an address such as `https://meet.example/#K7M2PQRSTU`. The part before `#` is the meeting point, and the part after it is the code. If the person types the code, use the usual meeting point of AnyOwl. It is named in [the package](https://github.com/limulidae/AnyOwl/blob/main/clients/js/phone.js).

## The letter

1. Make a WebRTC connection with one data channel, called `owl`, in order and reliable. Use a STUN server, so that you know your address outside.
2. Make an offer, and wait until its addresses are in it. There is only one letter, so nothing can follow later. Do not wait longer than about 2.5 seconds.
3. Seal `{"offer": "<the SDP>"}` with AES-256-GCM and the key to the computer. Take 12 random bytes as the nonce. The additional data is `<room> <name>`, with one space. The sealed text is nonce, ciphertext and tag, one after the other, as base64url.
4. Send `<name>.<sealed text>` as the body of a `POST` to `<meeting point>/<room>`.
5. The answer is sealed in the same way with the key to the phone. The additional data is your whole letter. In it is `{"answer": "<the SDP>"}`. If it does not open, drop it: it is not from the computer.

If the person entered a relay of their own, the answer also has `relays`, in the form that `RTCPeerConnection` takes as `iceServers`. If no direct connection comes about, send a new letter with these servers in use. Keep them for the next time.

A letter works once. Make a new one for each try.

| The meeting point says | |
| --- | --- |
| `404` `computer_off` | No computer waits in this room. It is off, asleep or offline, or the code is over. |
| `410` `not_linked` | The computer does not know this secret. The person removed your app, or the code is not good any more. |
| `413` `too_long` | A letter can have up to 16,000 characters. |
| `429` `busy` | Too many letters at once. Try again in a minute. |

## The channel

Each message is one JSON object, as on the WebSocket of a website. Send it in binary pieces of at most 16,000 bytes. The first byte of a piece is `0` if more pieces of the same message follow, and `1` if it is the last. The rest is the message in UTF-8. A message can have up to 32 MB.

### The first time

```
phone ▶ { "type": "hello", "protocol": 1, "app": "Pocket notes", "about": "…", "phone": "iPhone", "me": "…", "needs": { "web": true, "daily": 100 } }
owl   ▶ { "type": "waiting", "computer": "garden" }
          the person allows it on the computer
owl   ▶ { "type": "linked", "computer": "garden", "room": "…", "secret": "…" }
phone ▶ { "type": "kept" }
owl   ▶ { "type": "welcome", "computer": "garden", "app": "Pocket notes" }
owl   ▶ { "type": "status", "ready": true, "paused": false, "left": 300, "ai": [ … ] }      again whenever it changes
```

- `me` is a random text of 16 to 100 characters that you make for this one code. If the connection breaks before the person decided, come again with the same code and the same `me`. Somebody else with the code is turned away.
- Tell the person to look at their computer now, and name it.
- `secret` is the seed for later, as base64url. Store it with `room` and the address of the meeting point, where only your app can read it: in the Keychain or the Keystore. Say `kept` only after that.
- If the person says no, or takes too long, you get `{ "type": "no", "code": "refused" }`. With `code_wrong`, the code was used already.

### Every time after that

```
phone ▶ { "type": "hello", "protocol": 1 }
owl   ▶ { "type": "welcome", "computer": "garden", "app": "Pocket notes" }
owl   ▶ { "type": "status", … }
```

Send `hello` within 20 seconds. Then you can send `ask`, `stop`, `forget`, `ping` and `bye`, and you get the same events as [a website](README.md#2-every-time).

`bye` from the owl means that the person removed your app. Delete the secret. `bye` from you removes your app there.

### When the connection is lost

This happens each time the person puts the phone away. Connect again when your app is in front, and send open questions again with the same `id` and with `seen`. The AI is not asked twice. To find out whether a connection still lives, send `ping` and wait two or three seconds for `pong`.

## Rules

- An app on a phone gets answers as text and never folders or commands, as a website.
- Give the person a sentence for each thing that can go wrong. The two that they will meet are `computer_off`, and that there is [no direct connection](../docs/phone.md#when-no-direct-connection-is-possible).
- Do not put the secret into a backup that leaves the phone.

## The meeting point

You can run one yourself. [`meet/worker.js`](https://github.com/limulidae/AnyOwl/blob/main/meet/worker.js) is the one of AnyOwl, for Cloudflare's free plan. Any server can do the same:

- The owl opens a WebSocket at `/<room>` with the header `Authorization: Bearer <the secret of the room>`. Let it in only if the room follows from this secret, as described above. The newest connection replaces the one before.
- For each `POST`, send the owl `{"id": "…", "body": "<the letter>"}`. The owl answers `{"id": "…", "body": "<the answer>"}`. Without `body`, say `410`. If nothing comes in 12 seconds, say `404`.
- Allow every origin, so that web pages can use it. Store nothing.
- If a browser opens `/`, show a page that connects with the code after the `#`. The camera of a phone opens this address.
