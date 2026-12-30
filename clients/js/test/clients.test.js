// Both halves of the package against a real AnyOwl, with a stand-in for the AI. Needs Go to build the two.
import { execFileSync, spawn } from 'node:child_process'
import { createHash } from 'node:crypto'
import { EventEmitter } from 'node:events'
import { createServer } from 'node:http'
import { connect } from 'node:net'
import { mkdtempSync, readFileSync, writeFileSync, mkdirSync, statSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { after, before, test } from 'node:test'
import assert from 'node:assert/strict'
import anyowl, { OwlError } from '../index.js'
import { upgrade } from '../ws.js'
import { memoryBus, memoryStore, owlSite } from '../site.js'

const root = mkdtempSync(join(tmpdir(), 'owl-js-')), repo = new URL('../../..', import.meta.url).pathname.replace(/^\/([A-Z]:)/, '$1')
const exe = join(root, process.platform === 'win32' ? 'anyowl.exe' : 'anyowl'), model = join(root, 'standin.exe')
const wait = ms => new Promise(r => setTimeout(r, ms))
process.env.ANYOWL_HOME = join(root, 'home')
process.env.ANYOWL_NO_BROWSER = '1'
let standin, base, page

/** The person's half: what the page does when they press the button. */
const person = async (method, path, body) => {
  const r = await fetch(base + path, { method, headers: { 'X-Page-Key': page, 'content-type': 'application/json' }, body: body && JSON.stringify(body) })
  const v = r.status === 204 ? null : await r.json()
  assert.ok(r.ok, `${path}: ${JSON.stringify(v)}`)
  return v
}
const allow = async (rights = {}) => {
  for (;;) {
    const { links } = await person('GET', '/ui/state?rev=-1')
    if (links[0]) return person('POST', '/ui/links/' + links[0].id, { yes: true, rights: { most: 100, ...rights } }).then(() => links[0])
    await wait(50)
  }
}
const token = () => { let kept = null; return { get: async () => kept, set: async t => { kept = t } } }

before(async () => {
  execFileSync('go', ['build', '-o', exe, '.'], { cwd: repo, stdio: 'inherit' })
  execFileSync('go', ['build', '-o', model, './test/standin'], { cwd: repo, stdio: 'inherit' })
  standin = spawn(model, ['127.0.0.1:9796'], { stdio: 'ignore' })
  mkdirSync(process.env.ANYOWL_HOME, { recursive: true })
  writeFileSync(join(process.env.ANYOWL_HOME, 'state.json'), JSON.stringify({ ais: { ollama: { address: 'http://127.0.0.1:9796/v1' } }, apps: [], paths: [] }))
})
after(() => { try { execFileSync(exe, ['stop']) } catch { /* It never began. */ } standin.kill() })

test('a program brings AnyOwl along, asks the person once, and is answered', async () => {
  await assert.rejects(anyowl.connect({ app: 'Notes', keep: token() }), e => e instanceof OwlError && e.code === 'not_running' && /anyowl start/.test(e.fix))
  const asked = []
  const keep = token()
  const linking = anyowl.connect({ app: 'Notes', exe, keep, needs: { web: true }, onAsk: a => asked.push(a) })
  while (!asked.length) await wait(50)
  assert.match(asked[0].check, /^[A-Z2-9]{4}$/)
  const d = JSON.parse(readFileSync(join(process.env.ANYOWL_HOME, 'daemon.json')))
  base = `http://127.0.0.1:${d.port}`
  const ticket = /ticket=([^&\s]+)/.exec(execFileSync(exe, ['page'], { encoding: 'utf8' }))[1]
  page = (await (await fetch(base + '/ui/enter', { method: 'POST', body: JSON.stringify({ ticket }) })).json()).key
  assert.equal((await allow()).check, asked[0].check)
  const ai = await linking

  assert.equal(await ai.ask('Hi <<say Hello, Mei.>>'), 'Hello, Mei.')
  let words = []
  for await (const w of ai.ask('<<say one two three four>>')) words.push(w)
  assert.ok(words.length > 2)
  assert.equal(words.join(''), 'one two three four')
  assert.deepEqual(await ai.ask('<<say {"a": [1, 2]} >>', { schema: { type: 'object' } }), { a: [1, 2] })
  const whole = await ai.ask('x').whole
  assert.equal(whole.ai, 'ollama')
  assert.deepEqual(whole.used, { in: 90, out: 10 })

  const talk = ai.talk({ system: 'Be kind' })
  // That a question comes is no question. An AnyOwl that does not know it is no reason to fail, and nor is one that is gone.
  const left = (await ai.status()).left
  talk.soon()
  talk.soon({ model: 'x' })
  assert.equal((await fetch(base + '/v1/soon', { method: 'POST', headers: { Authorization: 'Bearer ' + await keep.get() }, body: '{"ai":"ollama"}' })).status, 204)
  assert.equal((await fetch(base + '/v1/soon', { method: 'POST', body: '{}' })).status, 401)
  assert.equal((await ai.status()).left, left)
  await talk.ask('I am Mei <<say Hi.>>')
  await talk.ask('Who am I? <<say Mei.>>')
  assert.match(talk.id, /^c_/)
  const last = (await (await fetch('http://127.0.0.1:9796/asked')).json()).at(-1)
  assert.match(last.body ?? last.Body, /I am Mei.*Be kind|Be kind.*I am Mei/s)

  const old = ai.talk({ id: 'c_forgotten' })
  await assert.rejects(old.ask('x'), e => e.code === 'not_found')
  assert.equal(await old.ask('<<say Here again.>>'), 'Here again.')

  await assert.rejects(ai.ask('x', { web: true }), e => e.code === 'not_allowed' && e.fix.length > 5)
  const slow = ai.ask('<<wait 30>> <<say never>>')
  await slow.events()[Symbol.asyncIterator]().next()
  await slow.stop()
  await assert.rejects(slow, { code: 'stopped' })
  await assert.rejects(ai.ask('<<wait 30>> <<say never>>', { signal: AbortSignal.timeout(300) }), { code: 'stopped' })

  // Known the second time: nobody is asked.
  const again = await anyowl.connect({ app: 'Notes', keep, onAsk: () => assert.fail('asked twice') })
  assert.equal((await again.status()).app, 'Notes')
  await again.unlink()
  await assert.rejects(ai.ask('x'), { code: 'not_linked' })
})

test('a refusal is an error with a name', async () => {
  const refused = assert.rejects(anyowl.connect({ app: 'Nosy', keep: token(), onAsk: () => {} }), { code: 'refused' })
  for (;;) {
    const { links } = await person('GET', '/ui/state?rev=-1')
    if (links[0]) { await person('POST', '/ui/links/' + links[0].id, { yes: false }); break }
    await wait(50)
  }
  await refused
})

test('the token is kept where only this person can read it', { skip: process.platform === 'win32' }, async () => {
  process.env.XDG_CONFIG_HOME = join(root, 'config')
  const linking = anyowl.connect({ app: 'My App!', onAsk: () => {} })
  await allow()
  await (await linking).unlink()
  const l2 = anyowl.connect({ app: 'My App!', onAsk: () => {} })
  await allow()
  await l2
  assert.equal(statSync(join(root, 'config', 'my-app', 'anyowl.token')).mode & 0o777, 0o600)
})

/** A site of several servers on one store and one bus. `move` ends the one that answers now and lets another take its place. */
async function site(n = 1) {
  const store = memoryStore(), shared = memoryBus(), all = []
  const far = { delay: 100, publish: (c, t) => setTimeout(() => shared.publish(c, t), 5), subscribe: async (c, f) => { await wait(1); return shared.subscribe(c, f) } }
  const port = 9790 + Math.floor(Math.random() * 5) * 2 + 100
  const url = `http://localhost:${port}/owl`
  const sites = Array.from({ length: n }, () => owlSite({ app: 'Tea house', url, store, bus: n > 1 ? far : shared, needs: { web: true } }))
  let at = 0
  const server = createServer((_, r) => r.end('tea'))
  server.on('upgrade', (req, socket, head) => { if (!sites[at].upgrade(req, socket, head)) socket.destroy() })
  await new Promise(r => server.listen(port, r))
  return { sites, url, move: () => { const was = sites[at]; at = (at + 1) % n; was.close() }, end: () => { sites.forEach(s => s.close()); server.close(); server.closeAllConnections() } }
}
const link = async (s, account) => {
  const l = await s.link(account, { name: account + '@example.com' })
  assert.equal(l.open, `anyowl://link?site=${encodeURIComponent(l.site)}&code=${l.code}`)
  await person('POST', '/ui/knock', { site: l.site, code: l.code })
  const asked = await allow()
  assert.equal(asked.account, account + '@example.com')
  assert.equal(asked.check, l.check)
  while (!(await s.status(account)).ready) await wait(50)
  return l
}

test('a site is answered by the person\'s own computer, through a broken line too', async t => {
  const { sites: [s], move, end } = await site()
  t.after(end)
  assert.deepEqual(await s.status('mei'), { linked: false, on: false, ready: false, paused: false, computer: undefined, ai: [], left: 0, asking: false, refused: false, computers: [] })
  const l = await link(s, 'mei')
  await assert.rejects(person('POST', '/ui/knock', { site: l.site, code: l.code }), /site_code/)
  const ai = s.ai('mei')
  ai.soon()
  assert.equal(await ai.ask('<<say Green or black?>>'), 'Green or black?')
  await assert.rejects(ai.ask('x', { folder: '/tmp' }), { code: 'not_allowed' })
  let words = ''
  const answer = ai.ask('<<wait 2>><<say 0123456789abcdefghij>>')
  setTimeout(move, 700)
  for await (const w of answer) words += w
  assert.equal(words, '0123456789abcdefghij')
  const slow = ai.ask('<<wait 30>> <<say never>>')
  await slow.events()[Symbol.asyncIterator]().next()
  await slow.stop()
  await assert.rejects(slow, { code: 'stopped' })
  // A stop reaches the computer although its line is down at that moment, and from a server that knows nothing but the name.
  for (const how of ['answer', 'name']) {
    const late = ai.ask('<<wait 30>> <<say never>>', { id: 'late-' + how })
    late.catch(() => {})
    await late.events()[Symbol.asyncIterator]().next()
    move()
    how === 'name' ? s.stop('mei', 'late-name') : late.stop()
    for (let i = 0; (await person('GET', '/ui/state?rev=-1')).going.length; i++) { assert.ok(i < 300, 'it still runs'); await wait(50) }
    await assert.rejects(late, { code: 'stopped' })
  }
  // Nobody else's computer answers.
  await assert.rejects(s.ai('tom').ask('x'), { code: 'not_linked' })
  const store = memoryStore()
  await store.putToken('t', { account: 'tom', computer: 'off', since: 1 })
  await assert.rejects(owlSite({ app: 'x', url: l.site, patience: 200, store }).ai('tom').ask('x'), { code: 'computer_off' })
  await s.unlink('mei')
  await wait(300)
  assert.equal((await s.status('mei')).linked, false)
})

for (const n of [1, 2]) test(`a no is known at once, and one of several computers can be unlinked, with ${n} server${n > 1 ? 's' : ''}`, async t => {
  const { sites, end } = await site(n), a = sites[0], b = sites.at(-1)
  t.after(end)
  const until = async f => { for (let i = 0; !f(await b.status('ida')); i++) { assert.ok(i < 100, JSON.stringify(await b.status('ida'))); await wait(20) } }
  const l = await a.link('ida')
  assert.equal((await b.status('ida')).asking, false)
  await person('POST', '/ui/knock', { site: l.site, code: l.code })
  await until(s => s.asking && !s.refused && !s.linked)
  await person('POST', '/ui/links/' + (await person('GET', '/ui/state?rev=-1')).links[0].id, { yes: false })
  await until(s => !s.asking && s.refused && !s.linked)
  assert.equal((await b.status('tom')).refused, false)
  await b.link('ida')
  await until(s => !s.refused)
  await link(a, 'ida')
  await link(a, 'ida')
  await until(s => s.computers.length === 2 && s.computers.every(c => c.on && c.ready && c.name) && !s.asking && !s.refused)
  await b.unlink('tom', (await b.status('ida')).computers[0].id)
  assert.equal((await b.status('ida')).computers.length, 2)
  await b.unlink('ida', (await b.status('ida')).computers[0].id)
  await until(s => s.computers.length === 1 && s.computers[0].on)
  await a.unlink('ida')
  await until(s => !s.linked)
})

test('a computer that is unlinked is gone at once, also when it was just calling, or is slow to hang up', async () => {
  const store = memoryStore(), s = owlSite({ app: 'Tea house', url: 'http://localhost/owl', store })
  const call = token => {
    const said = [], line = Object.assign(new EventEmitter(), { send: t => said.push(JSON.parse(t)), close: code => { line.closed ??= code } }) // It never hangs up.
    s.accept(line)
    line.emit('message', JSON.stringify({ type: 'hello', token }))
    return { said, line }
  }
  const keep = token => store.putToken(createHash('sha256').update(token).digest('hex'), { account: 'mei', computer: 'c', since: 1 })
  await keep('one')
  const one = call('one')
  await wait(20)
  one.line.emit('message', JSON.stringify({ type: 'status', ready: true, ai: [] }))
  await wait(20)
  assert.equal((await s.status('mei')).on, true)
  await s.unlink('mei')
  assert.deepEqual(one.said.map(m => m.type), ['welcome', 'bye'])
  assert.equal(one.line.closed, 1000)
  const now = await s.status('mei')
  assert.deepEqual([now.linked, now.on], [false, false])

  // Unlinked between the look at the token and the listening.
  await keep('two')
  const look = store.getToken
  store.getToken = async d => { const l = await look(d); store.getToken = look; await s.unlink('mei'); return l }
  const two = call('two')
  await wait(20)
  assert.deepEqual(two.said.map(m => m.type), ['refused'])
  assert.equal(two.line.closed, 1000)
})

test('a line that the other side ends is over at once', async t => {
  const server = createServer(), over = new Promise(go => server.on('upgrade', (req, socket, head) => upgrade(req, socket, head).on('close', () => go('over'))))
  await new Promise(go => server.listen(0, '127.0.0.1', go))
  t.after(() => server.close())
  const line = connect(server.address().port, '127.0.0.1')
  line.write('GET / HTTP/1.1\r\nHost: x\r\nConnection: Upgrade\r\nUpgrade: websocket\r\nSec-WebSocket-Version: 13\r\nSec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==\r\n\r\n')
  line.once('data', () => line.end())
  assert.equal(await Promise.race([over, wait(3000)]), 'over')
})

test('a site of several servers: the question comes up in one, the line ends in another, and moves', async () => {
  const { sites: [a, b], move, end } = await site(2)
  await link(a, 'tom')
  assert.equal(await b.ai('tom').ask('<<say From the other one.>>'), 'From the other one.')
  let words = ''
  const answer = b.ai('tom').ask('<<wait 3>><<say 0123456789abcdefghij>>')
  setTimeout(move, 1000)
  for await (const w of answer) words += w
  assert.equal(words, '0123456789abcdefghij')
  assert.equal((await a.status('tom')).on, true)
  end()
})

test('a website gives each person the file for their computer', async () => {
  const { getAnyOwl } = await import('../get.js')
  const chrome = os => ({ userAgent: `Mozilla/5.0 (${os}) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/143.0.0.0 Safari/537.36`, maxTouchPoints: 0 })
  assert.match(getAnyOwl(chrome('Windows NT 10.0; Win64; x64')), /AnyOwl-x64\.msi$/)
  assert.match(getAnyOwl(chrome('Macintosh; Intel Mac OS X 10_15_7')), /AnyOwl-Mac\.zip$/)
  assert.match(getAnyOwl(chrome('X11; Linux x86_64')), /INSTALL\.md#linux$/)
  assert.equal(getAnyOwl({ ...chrome('Macintosh; Intel Mac OS X 10_15_7'), maxTouchPoints: 5 }), '')
  assert.equal(getAnyOwl(chrome('Linux; Android 16; Pixel 9')), '')
})
