// Both halves of the package against a real ai-porter, with a stand-in for the AI. Needs Go to build the two.
import { execFileSync, spawn } from 'node:child_process'
import { createServer } from 'node:http'
import { mkdtempSync, readFileSync, writeFileSync, mkdirSync, statSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { after, before, test } from 'node:test'
import assert from 'node:assert/strict'
import porter, { PorterError } from '../index.js'
import { memoryBus, memoryStore, porterSite } from '../site.js'

const root = mkdtempSync(join(tmpdir(), 'porter-js-')), repo = new URL('../../..', import.meta.url).pathname.replace(/^\/([A-Z]:)/, '$1')
const exe = join(root, process.platform === 'win32' ? 'ai-porter.exe' : 'ai-porter'), model = join(root, 'standin.exe')
const wait = ms => new Promise(r => setTimeout(r, ms))
process.env.AI_PORTER_HOME = join(root, 'home')
process.env.AI_PORTER_NO_BROWSER = '1'
let standin, base, page

/** The person's half: what the page does when they press the button. */
const person = async (method, path, body) => {
  const r = await fetch(base + path, { method, headers: { cookie: page, 'content-type': 'application/json' }, body: body && JSON.stringify(body) })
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
  execFileSync('go', ['build', '-o', model, './cmd/standin'], { cwd: repo, stdio: 'inherit' })
  standin = spawn(model, ['127.0.0.1:9796'], { stdio: 'ignore' })
  mkdirSync(process.env.AI_PORTER_HOME, { recursive: true })
  writeFileSync(join(process.env.AI_PORTER_HOME, 'state.json'), JSON.stringify({ ais: { ollama: { address: 'http://127.0.0.1:9796/v1' } }, apps: [], paths: [] }))
})
after(() => { try { execFileSync(exe, ['stop']) } catch { /* It never began. */ } standin.kill() })

test('a program brings ai-porter along, asks the person once, and is answered', async () => {
  await assert.rejects(porter.connect({ app: 'Notes', keep: token() }), e => e instanceof PorterError && e.code === 'not_running' && /get it at/.test(e.message))
  const asked = []
  const keep = token()
  const linking = porter.connect({ app: 'Notes', exe, keep, needs: { web: true }, onAsk: a => asked.push(a) })
  while (!asked.length) await wait(50)
  assert.match(asked[0].check, /^[A-Z2-9]{4}$/)
  const d = JSON.parse(readFileSync(join(process.env.AI_PORTER_HOME, 'daemon.json')))
  base = `http://127.0.0.1:${d.port}`
  const ticket = /ticket=([^&\s]+)/.exec(execFileSync(exe, ['page'], { encoding: 'utf8' }))[1]
  page = (await fetch(base + '/ui/enter', { method: 'POST', body: JSON.stringify({ ticket }) })).headers.get('set-cookie').split(';')[0]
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
  await talk.ask('I am Mei <<say Hi.>>')
  await talk.ask('Who am I? <<say Mei.>>')
  assert.match(talk.id, /^c_/)
  const last = (await (await fetch('http://127.0.0.1:9796/asked')).json()).at(-1)
  assert.match(last.body ?? last.Body, /I am Mei.*Be kind|Be kind.*I am Mei/s)

  await assert.rejects(ai.ask('x', { web: true }), e => e.code === 'not_allowed' && e.fix.length > 5)
  const slow = ai.ask('<<wait 30>> <<say never>>')
  await slow.events()[Symbol.asyncIterator]().next()
  await slow.stop()
  await assert.rejects(slow, { code: 'stopped' })
  await assert.rejects(ai.ask('<<wait 30>> <<say never>>', { signal: AbortSignal.timeout(300) }), { code: 'stopped' })

  // Known the second time: nobody is asked.
  const again = await porter.connect({ app: 'Notes', keep, onAsk: () => assert.fail('asked twice') })
  assert.equal((await again.status()).app, 'Notes')
  await again.unlink()
  await assert.rejects(ai.ask('x'), { code: 'not_linked' })
})

test('a refusal is an error with a name', async () => {
  const linking = porter.connect({ app: 'Nosy', keep: token(), onAsk: () => {} })
  for (;;) {
    const { links } = await person('GET', '/ui/state?rev=-1')
    if (links[0]) { await person('POST', '/ui/links/' + links[0].id, { yes: false }); break }
    await wait(50)
  }
  await assert.rejects(linking, { code: 'refused' })
})

test('the token is kept where only this person can read it', { skip: process.platform === 'win32' }, async () => {
  process.env.XDG_CONFIG_HOME = join(root, 'config')
  const linking = porter.connect({ app: 'My App!', onAsk: () => {} })
  await allow()
  await (await linking).unlink()
  const l2 = porter.connect({ app: 'My App!', onAsk: () => {} })
  await allow()
  await l2
  assert.equal(statSync(join(root, 'config', 'my-app', 'ai-porter.token')).mode & 0o777, 0o600)
})

/** A site of several servers on one store and one bus. `move` ends the one that answers now and lets another take its place. */
async function site(n = 1) {
  const store = memoryStore(), shared = memoryBus(), all = []
  const far = { delay: 100, publish: (c, t) => setTimeout(() => shared.publish(c, t), 5), subscribe: async (c, f) => { await wait(1); return shared.subscribe(c, f) } }
  const port = 9790 + Math.floor(Math.random() * 5) * 2 + 100
  const url = `http://localhost:${port}/porter`
  const sites = Array.from({ length: n }, () => porterSite({ app: 'Tea house', url, store, bus: n > 1 ? far : shared, needs: { web: true } }))
  let at = 0
  const server = createServer((_, r) => r.end('tea'))
  server.on('upgrade', (req, socket, head) => { if (!sites[at].upgrade(req, socket, head)) socket.destroy() })
  await new Promise(r => server.listen(port, r))
  return { sites, url, move: () => { const was = sites[at]; at = (at + 1) % n; was.close() }, end: () => { sites.forEach(s => s.close()); server.close(); server.closeAllConnections() } }
}
const link = async (s, account) => {
  const l = await s.link(account, { name: account + '@example.com' })
  assert.equal(l.open, `ai-porter://link?site=${encodeURIComponent(l.site)}&code=${l.code}`)
  await person('POST', '/ui/knock', { site: l.site, code: l.code })
  const asked = await allow()
  assert.equal(asked.account, account + '@example.com')
  assert.equal(asked.check, l.check)
  while (!(await s.status(account)).ready) await wait(50)
  return l
}

test('a site is answered by the person\'s own computer, through a broken line too', async () => {
  const { sites: [s], move, end } = await site()
  assert.deepEqual(await s.status('mei'), { linked: false, on: false, ready: false, computer: undefined, ai: [], left: 0 })
  const l = await link(s, 'mei')
  await assert.rejects(person('POST', '/ui/knock', { site: l.site, code: l.code }), /site_code/)
  const ai = s.ai('mei')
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
  // Nobody else's computer answers.
  await assert.rejects(porterSite({ app: 'x', url: l.site, patience: 200 }).ai('tom').ask('x'), { code: 'computer_off' })
  await s.unlink('mei')
  await wait(300)
  assert.equal((await s.status('mei')).linked, false)
  end()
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
