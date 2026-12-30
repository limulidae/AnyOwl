// The meeting point: here a phone finds the person's computer. The computer waits in a room, the phone leaves one sealed letter there, and
// the computer answers it with another. After that the two talk to each other directly, and nothing of it comes by here. What is in the
// letters, this cannot read, and it cannot write one that either side would take for the other's: spec/phone.md. It stores nothing.
import { DurableObject } from 'cloudflare:workers'

const longest = 16_000   // Letters. An offer has about 1,500.
const patience = 12_000  // Milliseconds in which the computer answers.
const atOnce = 6         // Letters that wait in one room.
const aMinute = 40       // Letters that one room takes in a minute.

const say = (status, code) => Response.json({ code }, { status, headers: open })
const open = { 'Access-Control-Allow-Origin': '*', 'Cache-Control': 'no-store', 'X-Content-Type-Options': 'nosniff' }

// name is the room of a secret. Only who has the secret can wait in the room; who knows the name can only knock.
async function name(secret) {
  const sum = new Uint8Array(await crypto.subtle.digest('SHA-256', new TextEncoder().encode(secret)))
  return btoa(String.fromCharCode(...sum)).replaceAll('+', '-').replaceAll('/', '_').slice(0, 22)
}

// from is who asks: an address, or for the newer kind the network that one household has.
const from = request => {
  const ip = request.headers.get('CF-Connecting-IP') || ''
  return ip.includes(':') ? ip.split(':').slice(0, 4).join(':') : ip
}

export default {
  async fetch(request, env) {
    const room = /^\/([\w-]{22})$/.exec(new URL(request.url).pathname)?.[1]
    if (!room) return say(404, 'not_found')
    if (request.method === 'OPTIONS') return new Response(null, { status: 204, headers: { ...open, 'Access-Control-Allow-Methods': 'POST', 'Access-Control-Max-Age': '86400' } })
    if (!(await env.EACH.limit({ key: from(request) })).success) return say(429, 'busy')
    if (request.headers.get('Upgrade') === 'websocket') {
      const secret = /^Bearer ([\w-]{43})$/.exec(request.headers.get('Authorization'))?.[1]
      if (!secret || await name(secret) !== room) return say(403, 'not_yours')
    } else if (request.method !== 'POST') return say(405, 'not_found')
    else if (Number(request.headers.get('Content-Length')) > longest) return say(413, 'too_long')
    return env.ROOM.getByName(room).fetch(request)
  },
}

export class Room extends DurableObject {
  #waiting = new Map() // The letters that the computer has not answered yet.
  #came = []           // When the last ones came.

  async fetch(request) {
    if (request.headers.get('Upgrade') === 'websocket') {
      for (const old of this.ctx.getWebSockets()) old.close(4001, 'another took its place')
      const [there, here] = Object.values(new WebSocketPair())
      this.ctx.acceptWebSocket(here) // While nothing happens, the room sleeps and costs nothing.
      return new Response(null, { status: 101, webSocket: there })
    }
    const computer = this.ctx.getWebSockets().findLast(w => w.readyState === WebSocket.OPEN)
    if (!computer) return say(404, 'computer_off')
    const now = Date.now()
    this.#came = this.#came.filter(at => at > now - 60_000)
    if (this.#waiting.size >= atOnce || this.#came.length >= aMinute) return say(429, 'busy')
    this.#came.push(now)
    const id = crypto.randomUUID(), body = await request.text()
    if (body.length > longest) return say(413, 'too_long')
    const answer = await new Promise(done => {
      const late = setTimeout(done, patience, null)
      this.#waiting.set(id, v => { clearTimeout(late); done(v) })
      computer.send(JSON.stringify({ id, body }))
    })
    this.#waiting.delete(id)
    if (!answer) return say(404, 'computer_off') // It went to sleep, and its line is not known to be broken yet.
    return typeof answer.body === 'string' ? new Response(answer.body, { headers: open }) : say(410, 'not_linked')
  }

  webSocketMessage(computer, text) {
    if (typeof text !== 'string' || text.length > 2 * longest) return computer.close(1009, 'too long')
    let answer
    try { answer = JSON.parse(text) } catch { return computer.close(1003, 'not JSON') }
    this.#waiting.get(answer?.id)?.(answer)
  }

  webSocketClose() { this.#gone() }
  webSocketError() { this.#gone() }
  #gone() { if (!this.ctx.getWebSockets().some(w => w.readyState === WebSocket.OPEN)) for (const done of this.#waiting.values()) done(null) }
}
