// For an app on the person's phone, or any web page: it asks the AIs on the person's own computer, from anywhere. There is no server in
// between: phone and computer find each other at a meeting point that can read nothing, and then talk directly. In every browser; for apps
// that are not made of web pages, the whole of it is written down in spec/phone.md.
import { AI, OwlError } from './answer.js'

export { OwlError }

const usual = 'https://anyowl.anyowl.workers.dev' // Where AnyOwl's own meeting point is. A code from a picture names its own.
const outside = [{ urls: 'stun:stun.cloudflare.com:3478' }]
const piece = 16_000
const wait = ms => new Promise(r => setTimeout(r, ms))
const words = s => new TextEncoder().encode(s)

/** What went wrong, for the person: what happened, and what helps. */
const wrong = {
  busy: ['Too many devices are connecting at once.', 'Try again in a minute.'],
  code_wrong: ['This code does not work any more.', 'On your computer, open AnyOwl, press Add an app, then An app on your phone. Use the code that it shows now.'],
  computer_off: ['Your computer does not answer.', 'Check that it is on, awake and online, and that AnyOwl runs on it.'],
  meeting_off: ['Your computer cannot be looked for right now.', 'Check the internet connection of this device, then try again in a minute.'],
  no_way: ['Your computer was found, but the two networks let no direct connection through.', 'Change the network of this device: from mobile data to Wi-Fi, or from Wi-Fi to mobile data. In the same Wi-Fi as your computer it works almost always.'],
  no_way_here: ['Your computer was found, but the network of this device lets no direct connection out. Networks of companies, hotels and schools often do this.', 'Use mobile data or another Wi-Fi.'],
  no_way_there: ['Your computer was found, but its network lets no direct connection out. Networks of companies, hotels and schools often do this.', 'Connect the computer to another network, or enter a relay of your own on the AnyOwl page, under Settings.'],
  not_linked: ['Your computer does not know this app any more.', 'Connect it again with a new code from the AnyOwl page.'],
  offline: ['This device has no internet connection.', 'Connect it, then try again.'],
  refused: ['You did not allow this app on your computer.', 'To change this, connect it again with a new code.'],
}
const fail = (code, said) => { const [message, fix] = wrong[code] || wrong.meeting_off, [, where] = /^no_way_(.*)$/.exec(code) || []; return Object.assign(new OwlError({ code: where ? 'no_way' : code, message, fix, said }), where && { where }) }

// What is sealed, and with what

const b64 = b => btoa(Array.from(new Uint8Array(b), x => String.fromCharCode(x)).join('')).replaceAll('+', '-').replaceAll('/', '_').replaceAll('=', '')
const from64 = s => Uint8Array.from(atob(s.replaceAll('-', '+').replaceAll('_', '/')), c => c.charCodeAt(0))

/** The keys that follow from a secret. The browser keeps them so that no script can read them out, not even one of this app. */
async function derive(seed) {
  const base = await crypto.subtle.importKey('raw', seed, 'HKDF', false, ['deriveBits', 'deriveKey'])
  const how = what => ({ name: 'HKDF', hash: 'SHA-256', salt: new Uint8Array(), info: words('anyowl ' + what) })
  const box = (what, use) => crypto.subtle.deriveKey(how(what), base, { name: 'AES-GCM', length: 256 }, false, [use])
  const [name, room, to, from] = await Promise.all([crypto.subtle.deriveBits(how('name'), base, 128), crypto.subtle.deriveBits(how('room'), base, 256), box('to computer', 'encrypt'), box('to phone', 'decrypt')])
  return { name: b64(name), room: b64(await crypto.subtle.digest('SHA-256', words(b64(room)))).slice(0, 22), to, from }
}

async function fromCode(code) {
  const key = await crypto.subtle.importKey('raw', words(code), 'PBKDF2', false, ['deriveBits'])
  return new Uint8Array(await crypto.subtle.deriveBits({ name: 'PBKDF2', hash: 'SHA-256', salt: words('anyowl phone 1'), iterations: 600_000 }, key, 256))
}

/** Takes what a person typed, or what the picture of the code holds. */
export function readCode(text) {
  const [, at, code] = /^\s*(https?:\/\/[^/#\s]+)\/?#([\w-]+)\s*$/.exec(text) || [null, usual, text]
  const plain = String(code).toUpperCase().replace(/[^A-Z0-9]/g, '')
  return plain.length === 10 ? { at, code: plain } : null
}

/** The name of this device, for the page on the computer. */
async function device() {
  const n = globalThis.navigator ?? {}, a = n.userAgent || ''
  if (/iPhone/.test(a)) return 'iPhone'
  if (/iPad/.test(a) || /Macintosh/.test(a) && n.maxTouchPoints > 1) return 'iPad'
  const more = await n.userAgentData?.getHighEntropyValues?.(['model']).catch(() => null)
  return more?.model || (/Android/.test(a) ? 'Android phone' : /Windows/.test(a) ? 'Windows' : /Macintosh/.test(a) ? 'Mac' : /Linux/.test(a) ? 'Linux' : 'Phone')
}

/** Where the keys are: the browser's own store for this page. `get` gives what is kept, or nothing when no computer is known yet. */
export function kept(app) {
  const open = () => new Promise((yes, no) => {
    const r = indexedDB.open('anyowl', 1)
    r.onupgradeneeded = () => r.result.createObjectStore('homes')
    r.onsuccess = () => yes(r.result)
    r.onerror = () => no(r.error)
  })
  const run = async (how, f) => {
    const db = await open()
    try { return await new Promise((yes, no) => { const t = db.transaction('homes', how), r = f(t.objectStore('homes')); t.oncomplete = () => yes(r.result); t.onerror = () => no(t.error) }) } finally { db.close() }
  }
  return {
    get: () => run('readonly', s => s.get(app)),
    async set(homes) {
      await run('readwrite', s => homes ? s.put(homes, app) : s.delete(app))
      if (homes) navigator.storage?.persist?.().catch(() => {}) // Asks the browser not to throw it away when space is short.
    },
  }
}

// One direct line. Long messages go in pieces, each with a byte in front: 0 when more follows, 1 for the last.
class Line {
  #parts = []
  #heard = []
  #wake = () => {}
  over = false
  constructor(peer, channel) {
    this.peer = peer
    this.channel = channel
    channel.binaryType = 'arraybuffer'
    channel.bufferedAmountLowThreshold = 1 << 18
    channel.onmessage = e => {
      const b = new Uint8Array(e.data)
      this.#parts.push(b.subarray(1))
      if (b[0] !== 1) return
      const whole = new Uint8Array(this.#parts.reduce((n, p) => n + p.length, 0))
      let at = 0
      for (const p of this.#parts) { whole.set(p, at); at += p.length }
      this.#parts = []
      let m
      try { m = JSON.parse(new TextDecoder().decode(whole)) } catch { return }
      if (this.onsay) this.onsay(m)
      else { this.#heard.push(m); this.#wake() }
    }
    channel.onclose = () => this.end()
    peer.onconnectionstatechange = () => { if (['failed', 'closed'].includes(peer.connectionState)) this.end() }
  }
  async say(m) {
    const all = words(JSON.stringify(m))
    for (let at = 0; ; at += piece - 1) {
      while (this.channel.bufferedAmount > 1 << 20 && !this.over) await new Promise(r => { this.channel.onbufferedamountlow = r; setTimeout(r, 1000) })
      if (this.over) return
      const last = at + piece - 1 >= all.length, b = new Uint8Array(1 + Math.min(piece - 1, all.length - at))
      b[0] = last ? 1 : 0
      b.set(all.subarray(at, at + piece - 1), 1)
      try { this.channel.send(b) } catch { return this.end() }
      if (last) return
    }
  }
  /** The next message, before the questions begin. Null when the line ended. */
  async hear() {
    while (!this.#heard.length && !this.over) await new Promise(r => { this.#wake = r })
    return this.#heard.shift() ?? null
  }
  /** From here on every message goes to f. */
  listen(f) { this.onsay = f; for (const m of this.#heard.splice(0)) f(m) }
  end() {
    if (this.over) return
    this.over = true
    this.#wake()
    this.onend?.()
    this.peer.close()
  }
}

/** Finds the computer at the meeting point and builds a direct line to it. */
async function reach(at, keys, relays) {
  if (globalThis.navigator?.onLine === false) throw fail('offline')
  const peer = new RTCPeerConnection({ iceServers: [...outside, ...relays || []] }), channel = peer.createDataChannel('owl')
  try {
    // All ways to this device go into one letter. The one from outside is what counts; after it, not much is worth waiting for.
    let found = false
    const gathered = new Promise(done => {
      peer.onicecandidate = e => { if (!e.candidate) done(); else if (/ typ (srflx|relay)/.test(e.candidate.candidate)) { found = true; setTimeout(done, 250) } }
      setTimeout(done, 2500)
    })
    await peer.setLocalDescription(await peer.createOffer())
    await gathered
    const n = crypto.getRandomValues(new Uint8Array(12)), seal = { name: 'AES-GCM', iv: n, additionalData: words(`${keys.room} ${keys.name}`) }
    const letter = keys.name + '.' + b64(new Uint8Array([...n, ...new Uint8Array(await crypto.subtle.encrypt(seal, keys.to, words(JSON.stringify({ offer: peer.localDescription.sdp }))))]))
    let r
    try { r = await fetch(`${at}/${keys.room}`, { method: 'POST', body: letter, signal: AbortSignal.timeout(20_000) }) } catch (e) { throw fail('meeting_off', String(e)) }
    if (!r.ok) throw fail((await r.json().catch(() => ({}))).code || 'meeting_off', 'the meeting point answered ' + r.status)
    let answer
    try {
      const b = from64(await r.text())
      answer = JSON.parse(new TextDecoder().decode(await crypto.subtle.decrypt({ name: 'AES-GCM', iv: b.subarray(0, 12), additionalData: words(letter) }, keys.from, b.subarray(12))))
    } catch { throw fail('meeting_off', 'the answer was not sealed by your computer') }
    // With a relay at hand that was not known here before, no long wait for a direct way: a second letter names it.
    const more = answer.relays && JSON.stringify(answer.relays) !== JSON.stringify(relays), patience = !more ? 9000 : found ? 4000 : 0
    const line = new Line(peer, channel), open = new Promise((yes, no) => { channel.onopen = () => yes(line); line.onend = no; setTimeout(no, patience) })
    line.relays = answer.relays
    open.catch(() => {}) // It may fail before it is waited for.
    await peer.setRemoteDescription({ type: 'answer', sdp: answer.answer })
    try { return await open } catch {
      const there = / typ (srflx|relay)/.test(answer.answer)
      throw Object.assign(fail(!found ? 'no_way_here' : !there ? 'no_way_there' : 'no_way'), { relays: answer.relays })
    } finally { line.onend = undefined }
  } catch (e) {
    peer.close()
    throw e
  }
}

/** The same, and once more where the computer names a relay of the person's own that was not known before. The relay is kept for the next time. */
async function reachAgain(at, keys, relays) {
  try { return await reach(at, keys, relays) } catch (e) {
    if (e.code !== 'no_way' || !e.relays || JSON.stringify(e.relays) === JSON.stringify(relays)) throw e
    return reach(at, keys, e.relays)
  }
}

/**
 * Connects this app with the person's computer. The first time with `code`: ten letters that the AnyOwl page shows, or what is in the
 * picture there. After that without one; then it fails with `not_linked` if there is no computer yet.
 */
export async function connect({ app, about, needs, code, phone, keep = kept(app), onAsk = () => {}, onChange = () => {} } = {}) {
  if (!app) throw new TypeError('connect needs { app: "The name of your app" }')
  let homes = await keep.get() || [], line = null, going = null, last = null, left = false
  const open = new Map() // The questions on their way, by id.
  const told = new Set()

  const use = (home, l) => {
    line = l
    homes = [home, ...homes.filter(h => h !== home)]
    l.onend = () => { if (line === l) { line = null; last = null; onChange() } for (const q of open.values()) if (q.line === l) q.lost() }
    l.listen(m => {
      if (m.type === 'status') { last = m; for (const f of told) f(m); onChange() }
      else if (m.type === 'pong') l.pong?.()
      else if (m.type === 'bye') { homes = homes.filter(h => h !== home); keep.set(homes.length ? homes : null); l.end() }
      else open.get(m.id)?.heard(m)
    })
    onChange()
  }

  /** The first time: the person allows it on the computer. */
  const pair = async text => {
    const c = readCode(text)
    if (!c || !c.at) throw fail('code_wrong')
    const keys = await derive(await fromCode(c.code)), me = b64(crypto.getRandomValues(new Uint8Array(24))), name = phone || await device()
    for (let tries = 0, asked = false; ;) {
      let l
      try { l = await reachAgain(c.at, keys) } catch (e) {
        if (e.code === 'computer_off' || e.code === 'not_linked') throw fail(asked ? 'refused' : 'code_wrong')
        if (!asked || ++tries > 4) throw e
        await wait(1000 * tries)
        continue
      }
      await l.say({ type: 'hello', protocol: 1, app, about, needs, phone: name, me })
      for (let m; (m = await l.hear());) {
        if (m.type === 'waiting') { asked = true; onAsk({ app, computer: m.computer }) }
        else if (m.type === 'no') { l.end(); throw fail(m.code) }
        else if (m.type === 'linked') {
          const { name: n, to, from } = await derive(from64(m.secret))
          const home = { id: n, at: c.at, computer: m.computer, keys: { name: n, room: m.room, to, from }, relays: l.relays }
          homes = [home, ...homes]
          await keep.set(homes)
          await l.say({ type: 'kept' })
          await l.hear() // It says welcome.
          if (!l.over) use(home, l)
          return
        }
      }
      // The line broke while the person was reading. The same phone may come again with the code.
    }
  }

  /** The line to the computer: the one there is, or a new one. */
  const reached = () => {
    if (line && !line.over) return line
    going ||= (async () => {
      let first
      for (const home of homes.slice()) {
        try {
          const l = await reachAgain(home.at, home.keys, home.relays)
          await l.say({ type: 'hello', protocol: 1 })
          const m = await l.hear()
          if (m?.type === 'welcome') {
            if (m.computer && m.computer !== home.computer || JSON.stringify(l.relays) !== JSON.stringify(home.relays)) { home.computer = m.computer || home.computer; home.relays = l.relays; keep.set(homes) }
            use(home, l)
            return l
          }
          if (m?.type === 'bye') { homes = homes.filter(h => h !== home); await keep.set(homes.length ? homes : null); first ||= fail('not_linked') } else first ||= fail('computer_off')
          l.end()
        } catch (e) { first ||= e }
        if (first.code === 'offline' || first.code === 'meeting_off') break // Another computer is not found either.
      }
      throw first || fail('not_linked')
    })().finally(() => { going = null })
    return going
  }

  // A phone puts a page to sleep, and its lines end without a word. When the person looks again, it is tried at once.
  const look = async () => {
    const l = line
    if (left || !homes.length || globalThis.document?.visibilityState === 'hidden') return
    if (l) {
      const there = new Promise(r => { l.pong = () => r(true); setTimeout(r, 2500, false) })
      l.say({ type: 'ping' })
      if (await there) return
      l.end()
    }
    reached().catch(() => {})
  }
  globalThis.document?.addEventListener('visibilitychange', look)
  globalThis.addEventListener?.('online', look)

  if (code) await pair(code)
  else if (!homes.length) throw fail('not_linked')
  if (!line) await reached()

  const ai = new AI(question => {
    const id = question.id ?? b64(crypto.getRandomValues(new Uint8Array(12)))
    return {
      stop: async () => { await (await reached()).say({ type: 'stop', id }) },
      events: (async function* () {
        // The question goes on when the line breaks. Asked again by its id, it is the same one and gives what has not been seen.
        for (let seen = 0, tries = 0; ;) {
          let l
          try { l = await reached() } catch (e) {
            if (!['computer_off', 'meeting_off', 'offline', 'no_way'].includes(e.code) || ++tries > (seen ? 6 : 1)) throw e
            await wait(Math.min(1000 * 2 ** tries, 10_000))
            continue
          }
          const came = []
          let wake
          open.set(id, { line: l, heard: e => { came.push(e); wake?.() }, lost: () => { came.push(null); wake?.() } })
          try {
            l.say({ type: 'ask', ...question, id, seen })
            for (;;) {
              if (!came.length) await new Promise(r => { wake = r })
              const e = came.shift()
              if (!e) break
              tries = 0
              seen = e.n || seen
              yield e
              if (e.type === 'done' || e.type === 'error') return
            }
          } finally { open.delete(id) }
        }
      })(),
    }
  })
  return Object.defineProperties(ai, Object.getOwnPropertyDescriptors({
    /** The name of the computer that answers, and whether the line to it is there at this moment. */
    get computer() { return homes[0]?.computer },
    get connected() { return !!line && !line.over },
    /** What this app may do, and which AIs can answer it. */
    status: async () => { await reached(); return last ?? new Promise(r => { const f = m => { told.delete(f); r(m) }; told.add(f) }) },
    /** All computers of the person that this app knows, the one in use first. */
    get computers() { return homes.map(h => ({ id: h.id, name: h.computer })) },
    /** Goes to another one. */
    use: async id => { homes.sort((a, b) => (b.id === id) - (a.id === id)); await keep.set(homes); const l = line; line = null; l?.end(); await reached() },
    /** One more computer, with the code that its AnyOwl shows. */
    add: async more => { const l = line; line = null; l?.end(); await pair(more) },
    /** Tries now, and not only with the next question. */
    again: async () => { await reached() },
    /** Forgets a conversation. */
    forget: async id => { await (await reached()).say({ type: 'forget', id }) },
    /** Ends the connection with the computer for good. */
    unlink: async () => { const home = homes[0]; try { await (await reached()).say({ type: 'bye' }) } catch { /* It is removed here at least. */ } homes = homes.filter(h => h !== home); await keep.set(homes.length ? homes : null); await wait(200); line?.end() },
    /** Hangs up. The computer still knows this app. */
    close: () => { left = true; globalThis.document?.removeEventListener('visibilitychange', look); globalThis.removeEventListener?.('online', look); line?.end() },
  }))
}

export default { connect, kept, readCode, OwlError }
