// For the server of a website: the door that the AnyOwls of its people call at. Nobody's computer is called from here.
// The protocol is written down in spec/README.md, "The door of a website".
//
// A server may be many: the line to a person's computer ends in one of them, and the question may come up in another. So the two
// never meet but over a `bus`. In one server that is a map of functions; between several it is Redis or whatever they share.
import { createHash, randomBytes, randomInt, randomUUID } from 'node:crypto'
import { AI, OwlError } from './answer.js'
import { upgrade } from './ws.js'

export { OwlError }

const digest = s => createHash('sha256').update(String(s)).digest('hex')
const letters = 'ABCDEFGHJKMNPQRSTUVWXYZ23456789' // None that is taken for another.
const code = n => Array.from({ length: n }, () => letters[randomInt(letters.length)]).join('')
const wait = ms => new Promise(r => setTimeout(r, ms))

/** Keeps codes and links in memory: to try it out, and as the shape of a store of your own. */
export function memoryStore() {
  const codes = new Map(), tokens = new Map()
  return {
    async putCode(digest, link) { codes.set(digest, link) },
    async takeCode(digest) { const l = codes.get(digest); codes.delete(digest); return l },
    async putToken(digest, link) { tokens.set(digest, link) },
    async getToken(digest) { return tokens.get(digest) },
    async dropToken(digest) { tokens.delete(digest) },
    async listTokens(account) { return [...tokens].filter(([, l]) => l.account === account).map(([digest, l]) => ({ digest, ...l })) },
  }
}

/** The bus of a server that is one. */
export function memoryBus() {
  const all = new Map()
  return {
    delay: 0,
    publish(channel, text) { for (const f of [...(all.get(channel) ?? [])]) f(text) },
    subscribe(channel, f) {
      if (!all.has(channel)) all.set(channel, new Set())
      all.get(channel).add(f)
      return () => { all.get(channel)?.delete(f); if (!all.get(channel)?.size) all.delete(channel) }
    },
  }
}

export function owlSite({ app, about, needs, url, store = memoryStore(), bus = memoryBus(), patience = 75_000 }) {
  if (!app || !url) throw new TypeError('owlSite needs { app: "Your site", url: "https://your.site/owl" }')
  const delay = bus.delay ?? 300 // How long the other servers have to say which computers they hold.
  const lines = new Set()
  const tell = (channel, v) => bus.publish('owl:' + channel, JSON.stringify(v))
  const listen = (channel, f) => {
    const off = bus.subscribe('owl:' + channel, text => f(JSON.parse(text)))
    return Object.assign(() => Promise.resolve(off).then(f => f?.()), { ready: off })
  }

  // Who is being asked by their AnyOwl, and who said no. The server that held the line knows it, and answers for it when one asks who is here.
  const asked = new Map()
  function ask(account, state) {
    asked.get(account)?.end()
    const at = Date.now(), here = () => tell('asked:' + account, { state, at })
    const end = () => { clearTimeout(late); for (const off of offs) off(); if (asked.get(account)?.end === end) asked.delete(account) }
    const offs = [listen('who:' + account, here), listen('new:' + account, m => { if (m.linked || state === 'no') end() })]
    const late = setTimeout(end, 15 * 60_000)
    late.unref?.()
    asked.set(account, { state, end })
    here()
  }

  /** One line, from hello to the end. `line` has send(text) and close(code), and tells on('message') and on('close'). */
  function accept(line) {
    let link = null, me = null, turn = Promise.resolve(), over = false, answered = false
    const offs = []
    const say = v => { if (!over) line.send(JSON.stringify(v)) }
    const late = setTimeout(() => { if (!me && !link) line.close(1002) }, 10_000)
    late.unref?.()
    const here = () => { if (me?.status && !over) tell('at:' + me.account, { key: me.key, computer: me.computer, since: me.since, status: me.status }) }

    /** From now on nobody counts on this line, though the other side may take a moment to hang up. */
    function leave() {
      if (over) return
      over = true
      clearTimeout(late)
      lines.delete(line)
      if (link && !answered && asked.get(link.account)?.state === 'asking') asked.get(link.account).end()
      for (const off of offs) off()
      if (me) tell('at:' + me.account, { key: me.key, since: me.since, status: null })
    }

    async function first(m) {
      if (link) {
        answered = true
        if (m.type === 'no') { ask(link.account, 'no'); return line.close(1000) }
        if (m.type !== 'agree') return line.close(1002)
        const token = randomBytes(32).toString('base64url')
        await store.putToken(digest(token), { account: link.account, computer: String(m.computer || '').slice(0, 100), since: Date.now() })
        tell('new:' + link.account, { linked: true })
        say({ type: 'linked', token })
        return line.close(1000)
      }
      if (m.type !== 'hello') return line.close(1002)
      if (m.code) {
        const l = await store.takeCode(digest(String(m.code).toUpperCase()))
        if (!l || l.until < Date.now()) { say({ type: 'refused' }); return line.close(1000) }
        link = l
        if (over) return
        ask(link.account, 'asking')
        return say({ type: 'who', app, about, needs, account: l.name || l.account })
      }
      const key = digest(m.token || ''), l = await store.getToken(key)
      if (over) return
      if (!l) { say({ type: 'refused' }); return line.close(1000) }
      me = { account: l.account, computer: l.computer, key, since: `${Date.now()}-${randomInt(1e9)}`, status: null }
      // What is said to this computer, from whichever server; and the question who is here.
      offs.push(listen('to:' + key, m => { say(m); if (m.type === 'bye') { leave(); line.close(1000) } }), listen('who:' + me.account, here))
      await Promise.all(offs.map(o => o.ready))
      // Unlinked just before we listened: then nobody told this line.
      if (!await store.getToken(key)) { say({ type: 'refused' }); leave(); return line.close(1000) }
      if (over) return
      line.known = true // From here on it may send long answers.
      say({ type: 'welcome' })
    }

    async function hear(m) {
      if (!me) return first(m)
      if (m.type === 'status') { me.status = m; return here() }
      if (m.type === 'bye') { await store.dropToken(me.key); leave(); return line.close(1000) }
      if (typeof m.id === 'string') tell('from:' + m.id, { ...m, key: me.key })
    }

    lines.add(line)
    line.on('message', text => {
      let m
      try { m = JSON.parse(text) } catch { return line.close(1003) }
      turn = turn.then(() => hear(m)).catch(() => line.close(1011))
    })
    line.on('close', leave)
  }

  /** Follows which of a person's computers are here. `now` gives the one to ask. */
  function follow(account) {
    const all = new Map()
    let wake = () => {}
    const off = listen('at:' + account, v => {
      if (v.status) all.set(v.key, v)
      else if (all.get(v.key)?.since === v.since) all.delete(v.key) // Not a line that came after it.
      wake()
    })
    const now = key => [...all.values()].filter(l => !key || l.key === key).sort((a, b) => b.status.ready - a.status.ready || (b.since > a.since ? 1 : -1))[0]
    return { off, now, all: key => [...all.values()].filter(l => !key || l.key === key), news: ms => Promise.race([new Promise(r => { wake = r }), ...ms ? [wait(ms)] : []]), ask: () => tell('who:' + account, {}) }
  }

  /** Tells a computer to stop, and again when its line comes back, until the question is over. Without a key it may be any of them. */
  async function stopAt(account, key, id) {
    const f = follow(account), told = new Set()
    let over = false
    const off = listen('from:' + id, e => { over ||= e.type === 'done' || e.type === 'error' })
    try {
      await f.ask()
      for (let end = Date.now() + patience; !over && Date.now() < end;) {
        for (const l of f.all(key)) if (!told.has(l.since)) {
          told.add(l.since)
          tell('to:' + l.key, { type: 'stop', id })
          end = Math.min(end, Date.now() + 10_000) // It heard it, or its line broke just then and is back before that.
        }
        await Promise.race([f.news(), new Promise(r => setTimeout(r, 500).unref?.())]) // It does not keep a server from ending.
      }
    } finally { off(); f.off() }
  }

  return {
    accept,

    /** For Node: server.on('upgrade', (req, socket, head) => site.upgrade(req, socket, head)). False when it was not for this door. */
    upgrade(req, socket, head) {
      if (new URL(req.url, 'http://x').pathname !== new URL(url).pathname) return false
      const line = upgrade(req, socket, head)
      if (line) accept(line)
      return true
    },

    /** A code for the person who is signed in, good once and for ten minutes. `name` is how they know their account. */
    async link(account, { name } = {}) {
      const all = code(10)
      await store.putCode(digest(all), { account, name, until: Date.now() + 10 * 60_000 })
      tell('new:' + account, {})
      const to = `site=${encodeURIComponent(url)}&code=${all}`
      return { code: all, check: all.slice(0, 4), site: url, open: 'anyowl://link?' + to, openRunning: 'http://127.0.0.1:7717/connect#' + to }
    },

    /** Whether the person linked a computer, what the one that would answer says of itself, and which others there are. */
    async status(account) {
      let last = null
      const f = follow(account), off = listen('asked:' + account, a => { if (!last || a.at >= last.at) last = a })
      try {
        const kept = await store.listTokens(account)
        await off.ready
        await f.ask()
        for (const end = Date.now() + delay; !(f.now()?.status.ready && f.all().length >= kept.length) && Date.now() < end;) await f.news(end - Date.now())
        const l = f.now()
        return {
          linked: !!l || kept.length > 0, on: !!l, ready: !!l?.status.ready, paused: !!l?.status.paused, computer: l?.computer, ai: l?.status.ai ?? [], left: l?.status.left ?? 0,
          asking: last?.state === 'asking', refused: last?.state === 'no',
          computers: kept.map(k => { const s = f.now(k.digest)?.status; return { id: k.digest, name: k.computer, since: k.since, on: !!s, ready: !!s?.ready, paused: !!s?.paused } }),
        }
      } finally { f.off(); off() }
    },

    /** The person's own AI. */
    ai: account => new AI(question => {
      const id = question.id ?? randomUUID(), got = []
      let wake = () => {}, stopped = false, to = null, over = false, ended = () => {}
      const end = new Promise(r => { ended = r })
      const come = e => { got.push(e); wake() }
      return {
        async stop() {
          if (over) return
          stopped = true
          if (!to) come({ type: 'error', code: 'stopped', message: 'The question was stopped.', fix: 'Ask again if you still want an answer.' })
          if (to || question.id) stopAt(account, to?.key, id) // Asked before under this name, it may be running at one of them.
          await Promise.race([end, wait(10_000)])
        },
        events: (async function* () {
          const f = follow(account)
          let seen = 0
          const off = listen('from:' + id, ({ key, ...e }) => {
            if (key !== to?.key || e.n <= seen && e.type !== 'done' && e.type !== 'error') return // The end counts, whatever its number.
            seen = e.n ?? seen
            come(e)
          })
          try {
            await f.ask()
            const began = Date.now()
            if (!f.now()) {
              await f.news(Math.max(20, delay))
              if (!f.now() && !(await store.listTokens(account)).length) throw new OwlError({ code: 'not_linked', message: 'Your AnyOwl is not connected to this website.', fix: 'Connect it first.' })
            }
            for (let lost = began; ;) {
              while (got.length) {
                const e = got.shift()
                over = e.type === 'done' || e.type === 'error'
                yield e
                if (over) return
              }
              // Asked of one computer, it stays with that one; when its line comes back, it goes on from what was seen.
              const l = f.now(to?.key)
              if (l && l.since !== to?.since && (l.status.ready || to || Date.now() - began >= delay)) {
                to = l
                if (stopped) tell('to:' + l.key, { type: 'stop', id }) // A stop counts for what comes after it too; asked again, it tells its end.
                tell('to:' + l.key, { ...question, type: 'ask', id, seen })
              }
              if (l) lost = Date.now()
              else if (Date.now() - lost > patience) throw new OwlError({ code: 'computer_off', message: 'Your computer is not connected.', fix: 'Turn it on, and check that AnyOwl is running there.' })
              if (!got.length) await Promise.race([new Promise(r => { wake = r }), f.news(to ? 1000 : Math.max(20, Math.min(1000, delay)))])
            }
          } finally { off(); f.off(); ended() }
        })(),
      }
    }, async question => {
      const f = follow(account)
      try {
        await f.ask()
        if (!f.now()) await f.news(Math.max(20, delay))
        const l = f.now()
        if (l?.status.ready) tell('to:' + l.key, { ...question, type: 'soon' })
      } finally { f.off() }
    }),

    /** Stops a question by the `id` it was asked with, from anywhere: another request, or after this server was started anew. */
    stop(account, id) { stopAt(account, null, id).catch(() => {}) },

    /** Forgets all of a person's computers, or the one with this `id` from status(). */
    async unlink(account, computer) {
      for (const t of await store.listTokens(account)) {
        if (computer !== undefined && t.digest !== computer) continue
        await store.dropToken(t.digest)
        tell('to:' + t.digest, { type: 'bye' })
      }
    },

    /** Before this server ends: the owls call again right away, at whatever takes its place. */
    close() { for (const l of [...lines]) l.close(1012) },
  }
}
