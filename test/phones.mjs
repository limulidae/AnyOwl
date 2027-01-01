// The page for phones in the browsers that people have on them, and not in Chrome alone: Firefox, Safari on a Mac, and Safari on a
// simulated iPhone. Each comes with a code, the person allows it, and it asks. node test/phones.mjs firefox|safari|iphone …
// Needs what test/phone.mjs needs; Firefox: npx playwright-core install firefox.
import { execFile, execFileSync, spawn } from 'node:child_process'
import { chmodSync, copyFileSync, mkdirSync, mkdtempSync, readFileSync, rmSync } from 'node:fs'
import { createRequire } from 'node:module'
import { tmpdir } from 'node:os'
import { join, resolve } from 'node:path'
import { promisify } from 'node:util'

const root = mkdtempSync(join(tmpdir(), 'AnyOwl-')), pictures = resolve('test/pictures'), programs = join(root, 'programs'), exe = join(root, 'anyowl')
const port = 8900 + process.pid % 90, meet = `http://localhost:${port}`, kinds = process.argv.slice(2)
const env = { ...process.env, ANYOWL_HOME: join(root, 'home'), ANYOWL_NO_BROWSER: '1', ANYOWL_NO_SAMPLES: '1', ANYOWL_MEET: meet, PATH: programs + ':' + process.env.PATH }
const wait = ms => new Promise(r => setTimeout(r, ms)), owl = (...a) => execFileSync(exe, a, { env, encoding: 'utf8' }), run = async (...a) => (await promisify(execFile)(a[0], a.slice(1), { encoding: 'utf8', maxBuffer: 1e8 })).stdout
for (const d of [programs, pictures]) mkdirSync(d, { recursive: true })
execFileSync('go', ['build', '-o', exe, '.'], { stdio: 'inherit' })
execFileSync('node', ['meet/build.mjs'])
copyFileSync('test/pretend/claude', join(programs, 'claude'))
chmodSync(join(programs, 'claude'), 0o755)
const point = spawn(process.execPath, [join(createRequire(import.meta.url).resolve('wrangler/package.json'), '../bin/wrangler.js'), 'dev', '--config', 'meet/wrangler.jsonc', '--port', String(port), '--ip', '127.0.0.1', '--inspector-port', '0'], { env: { ...process.env, WRANGLER_SEND_METRICS: 'false', CI: '1' }, stdio: 'ignore', detached: true })
const until = async (what, f, ms = 60_000) => { for (const end = Date.now() + ms; Date.now() < end; await wait(200)) { const v = await Promise.resolve().then(f).catch(() => null); if (v) return v } throw new Error(what) }

const ways = {
  async firefox() {
    const { firefox } = await import('playwright-core'), b = await firefox.launch(), p = await (await b.newContext({ viewport: { width: 390, height: 760 } })).newPage()
    return { open: at => p.goto(at), run: f => p.evaluate(`(${f})()`), picture: path => p.screenshot({ path }), end: () => b.close() }
  },
  async safari() {
    const at = 'http://127.0.0.1:' + (port + 100), d = spawn('safaridriver', ['-p', String(port + 100)], { stdio: 'inherit' })
    const say = async (path, body, method = 'POST') => { const r = await (await fetch(at + path, { method, body: body && JSON.stringify(body) })).json(); if (r.value?.error) throw new Error(r.value.message); return r.value }
    const { sessionId } = await until('safaridriver does not start', () => say('/session', { capabilities: { alwaysMatch: { browserName: 'safari' } } })), s = '/session/' + sessionId
    return { open: url => say(s + '/url', { url }), run: f => say(s + '/execute/async', { script: `const done = arguments[0]; (${f})().then(done, e => done('WRONG ' + e.message))`, args: [] }), picture: async path => (await import('node:fs')).writeFileSync(path, Buffer.from(await say(s + '/screenshot', null, 'GET'), 'base64')), end: async () => { await say(s, null, 'DELETE').catch(() => {}); d.kill() } }
  },
  async iphone() {
    const all = Object.entries(JSON.parse(await run('xcrun', 'simctl', 'list', 'devices', 'available', '-j')).devices).filter(([k]) => k.includes('iOS')).sort(([a], [b]) => b.localeCompare(a, 'en', { numeric: true })).flatMap(([, v]) => v), one = all.find(d => /^iPhone/.test(d.name))
    console.log('     ' + one.name)
    await run('xcrun', 'simctl', 'bootstatus', one.udid, '-b')
    return { open: at => run('xcrun', 'simctl', 'openurl', one.udid, at), picture: path => run('xcrun', 'simctl', 'io', one.udid, 'screenshot', '--type=jpeg', path), end: () => run('xcrun', 'simctl', 'shutdown', one.udid) }
  },
}

let failed = false
try {
  await until('the meeting point does not start', async () => (await fetch(meet)).ok)
  const base = 'http://127.0.0.1:' + new URL(owl('page').split('\n')[0]).port, ticket = /ticket=([^&\s]+)/.exec(owl('page'))[1]
  const { key } = await (await fetch(base + '/ui/enter', { method: 'POST', body: JSON.stringify({ ticket }) })).json()
  const ui = async (method, path, body) => { const r = await fetch(base + path, { method, headers: { 'X-Page-Key': key }, body: body && JSON.stringify(body) }); return r.status === 204 ? null : r.json() }
  await until('Claude is not found', async () => (await ui('GET', '/ui/state?rev=-1')).ai?.some(a => a.ready))
  for (const kind of kinds) {
    let phone
    try {
      phone = await ways[kind]()
      const { address } = await ui('POST', '/ui/phone', { new: true })
      await phone.open(address)
      const link = await until('it does not come', async () => (await ui('GET', '/ui/state?rev=-1')).links[0], 90_000)
      await ui('POST', '/ui/links/' + link.id, { yes: true, rights: { most: 100 } })
      await until('it is not connected', async () => (await ui('GET', '/ui/state?rev=-1')).apps.some(a => a.line?.on))
      if (phone.run) {
        const said = await phone.run(`async () => { while (!document.querySelector('#page.talk')) await new Promise(r => setTimeout(r, 100)); const f = document.querySelector('textarea'); f.value = 'Which seeds go in first?'; f.dispatchEvent(new Event('input')); document.querySelector('.send').click(); while (!document.querySelector('.by')) await new Promise(r => setTimeout(r, 100)); return document.querySelector('.answer').innerText }`)
        if (!/five centimetres deep/.test(said)) throw new Error('the answer is ' + said)
      }
      await wait(1500)
      await phone.picture(join(pictures, `phones-${kind}.jpg`))
      for (const a of (await ui('GET', '/ui/state?rev=-1')).apps) await ui('DELETE', '/ui/apps/' + a.id)
      console.log(`ok   ${kind}, as ${link.account}`)
    } catch (e) {
      failed = true
      console.log(`NOT  ${kind}: ${e.message}`)
      try { await phone?.picture(join(pictures, `phones-${kind}-failed.jpg`)) } catch { /* No picture then. */ }
    } finally { await phone?.end() }
  }
} finally {
  try { owl('stop') } catch { /* It does not run. */ }
  try { process.kill(-point.pid, 'SIGKILL') } catch { /* Gone. */ }
  await wait(300)
  rmSync(root, { recursive: true, force: true, maxRetries: 5 })
}
process.exit(failed ? 1 : 0)
