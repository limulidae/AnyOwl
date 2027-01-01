// The real programs behind a real AnyOwl, against a stand-in for their companies: words come as they are written, an answer is done at its
// last word, and a program is opened before the question where one is likely. What was opened in vain asks nobody and is gone soon.
//   node test/soon.mjs                 with the programs on the PATH, or in the folders in ANYOWL_TEST_PATH
// With MEASURE=<times> it only says how long each step takes, also for an older AnyOwl at EXE.
import { spawn, execFileSync } from 'node:child_process'
import { mkdirSync, mkdtempSync, readFileSync, writeFileSync } from 'node:fs'
import { createHash } from 'node:crypto'
import { createServer } from 'node:net'
import { homedir } from 'node:os'
import { delimiter, join } from 'node:path'
import assert from 'node:assert/strict'

const win = process.platform === 'win32', wait = ms => new Promise(r => setTimeout(r, ms))
// Codex keeps nothing under the system's folder for passing files.
const root = mkdtempSync(join(process.env.ANYOWL_TEST_ROOT ?? homedir(), 'anyowl-soon-')), home = join(root, 'home'), person = join(root, 'person')
for (const d of [home, person]) mkdirSync(d, { recursive: true })
const program = name => join(root, name + (win ? '.exe' : ''))
const exe = process.env.EXE ?? program('anyowl'), times = Number(process.env.MEASURE ?? 0)
if (!process.env.EXE) execFileSync('go', ['build', '-o', exe, '.'], { stdio: 'inherit' })
execFileSync('go', ['build', '-o', program('standin'), './test/standin'], { stdio: 'inherit' })
const port = await new Promise(r => { const s = createServer().listen(0, '127.0.0.1', () => { const { port } = s.address(); s.close(() => r(port)) }) })
const company = `http://127.0.0.1:${port}`, standin = spawn(program('standin'), [`127.0.0.1:${port}`], { stdio: 'inherit' })
const put = (path, text) => { mkdirSync(join(path, '..'), { recursive: true }); writeFileSync(path, text) }
const at = (...p) => join(person, ...p)

put(at('.config', 'opencode', 'opencode.json'), JSON.stringify({ provider: { stand: { npm: '@ai-sdk/anthropic', options: { baseURL: company + '/v1', apiKey: 'stand-in' }, models: { m: { name: 'm' } } } }, model: 'stand/m', small_model: 'stand/m' }))
put(at('.local', 'share', 'opencode', 'auth.json'), JSON.stringify({ stand: { type: 'api', key: 'stand-in' } }))
mkdirSync(at('.codex'), { recursive: true })
const all = { HOME: person, USERPROFILE: person, NO_PROXY: '127.0.0.1', HTTP_PROXY: '', HTTPS_PROXY: '' }
const ais = {
  claude: { env: { ...all, CLAUDE_CONFIG_DIR: at('.claude'), ANTHROPIC_BASE_URL: company, ANTHROPIC_API_KEY: 'stand-in', CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC: '1' } },
  codex: { env: { ...all, CODEX_HOME: at('.codex'), STAND_IN_KEY: 'stand-in', OPENAI_API_KEY: 'stand-in' }, extra: ['-c', 'model_provider="stand"', '-c', `model_providers.stand={name="stand",base_url="${company}/v1",wire_api="responses",env_key="STAND_IN_KEY"}`, '-c', 'model="gpt-5.5"'] },
  copilot: { env: { ...all, COPILOT_HOME: at('.copilot'), COPILOT_CACHE_HOME: at('.copilot-cache'), COPILOT_OFFLINE: 'true', COPILOT_PROVIDER_BASE_URL: company + '/v1', COPILOT_PROVIDER_TYPE: 'anthropic', COPILOT_PROVIDER_API_KEY: 'stand-in-key', COPILOT_MODEL: 'stand-in' } },
  opencode: { env: { ...all, XDG_CONFIG_HOME: at('.config'), XDG_DATA_HOME: at('.local', 'share'), OPENCODE_DISABLE_MODELS_FETCH: '1' } },
}
// Codex takes a key only from its own file.
put(at('.codex', 'auth.json'), JSON.stringify({ OPENAI_API_KEY: 'stand-in' }))
const token = 'owl_' + 'x'.repeat(43), other = 'owl_' + 'y'.repeat(43)
const app = (id, token) => ({ id, kind: 'local', name: id, token: createHash('sha256').update(token).digest('hex'), paused: false, rights: { commands: 'no', folders: [], most: 100000, web: false }, since: new Date(), used: { day: '', count: 0 } })
put(join(home, 'state.json'), JSON.stringify({ ais, apps: [app('chat', token), app('other', other)], paths: (process.env.ANYOWL_TEST_PATH ?? process.env.PATH).split(delimiter), order: [], paused: false }))
const env = { ...process.env, ANYOWL_HOME: home, ANYOWL_NO_BROWSER: '1', ANYOWL_NO_SAMPLES: '1' }
const owl = spawn(exe, ['run'], { env, stdio: ['ignore', 'inherit', 'inherit'] })
let base
for (let i = 0; !base; i++) { if (i > 100) throw new Error('it does not start'); await wait(100); try { base = `http://127.0.0.1:${JSON.parse(readFileSync(join(home, 'daemon.json'))).port}` } catch {} }
const call = (method, path, body, key = token) => fetch(base + path, { method, headers: { Authorization: 'Bearer ' + key, ...body && { 'Content-Type': 'application/json' } }, body: body && JSON.stringify(body) })
const status = async () => (await call('GET', '/v1/status')).json()
const asked = async () => (await (await fetch(company + '/asked')).json()).length

/** Asks, and tells when each thing came, in ms. */
async function ask(question) {
  const began = performance.now(), out = { words: 0 }
  const r = await call('POST', '/v1/ask', { ...question, stream: true })
  let rest = ''
  for await (const part of r.body.pipeThrough(new TextDecoderStream())) {
    const lines = (rest + part).split('\n')
    rest = lines.pop()
    for (const e of lines.filter(Boolean).map(JSON.parse)) {
      const ms = performance.now() - began
      if (e.type === 'text') { out.first ??= ms; out.last = ms; out.words++ }
      if (e.type === 'done' || e.type === 'error') { out.done = ms; out.end = e; out.first ??= ms; out.last ??= ms }
    }
  }
  assert.equal(out.end.type, 'done', JSON.stringify(out.end))
  return out
}

/** The programs that are there because of us. */
const running = () => {
  const list = win ? execFileSync('powershell', ['-NoProfile', '-c', 'Get-CimInstance Win32_Process | ForEach-Object { "$($_.ProcessId) $($_.ParentProcessId) $($_.Name)" }'], { encoding: 'utf8' }) : execFileSync('ps', ['-eo', 'pid,ppid,comm'], { encoding: 'utf8' })
  const each = list.split('\n').map(l => l.trim().split(/\s+/)), out = []
  for (const mine = [String(owl.pid)]; mine.length;) { const p = mine.pop(); for (const [pid, by, name] of each) if (by === p) { mine.push(pid); if (!/conhost/i.test(name ?? '')) out.push(name) } }
  return out
}
const until = async (what, f, most = 20000) => { for (const end = Date.now() + most; ; await wait(200)) { if (await f()) return; assert.ok(Date.now() < end, what) } }

let failed
try {
  // A program that was just installed takes its time.
  let here = []
  for (const end = Date.now() + 40000; here.length < Object.keys(ais).length && Date.now() < end; await wait(500)) here = (await status()).ai.filter(a => a.ready && a.id in ais).map(a => a.id)
  if (process.env.ONLY) here = here.filter(a => process.env.ONLY.includes(a))
  assert.ok(here.length, 'no AI is there')
  console.log('Here:', here.join(', '))
  const middle = list => list.sort((a, b) => a - b)[list.length >> 1]
  for (const ai of here) {
    await ask({ text: 'warm up <<say x>>', ai })
    if (times) {
      const rows = { alone: [], next: [], soon: [] }
      for (let i = 0; i < times; i++) {
        rows.alone.push(await ask({ text: '<<slow>>', ai }))
        const first = await ask({ text: 'My number is 4711 <<say ok>>', ai, remember: true })
        await wait(3000)
        rows.next.push(await ask({ text: '<<slow>>', ai, after: first.end.conversation }))
        if (process.env.SOON) { await call('POST', '/v1/soon', { ai }); await wait(3000); rows.soon.push(await ask({ text: '<<slow>>', ai })) }
      }
      // The stand-in thinks for 500 ms, and writes for 2900.
      for (const [name, l] of Object.entries(rows)) if (l.length) console.log(`RESULT ${process.platform} ${ai} ${name}: first word ${Math.round(middle(l.map(x => x.first)))}, done after the last ${Math.round(middle(l.map(x => x.done - x.last)))}, all ${Math.round(middle(l.map(x => x.done)))} ms`)
      continue
    }
    const slow = await ask({ text: '<<slow>>', ai })
    console.log(`${ai}: first word ${Math.round(slow.first)} ms, last ${Math.round(slow.last)}, done ${Math.round(slow.done)}, ${slow.words} pieces`)
    assert.ok(slow.words > 10 && slow.last - slow.first > 2000, `${ai} does not write word by word`)

    // Said that a question comes, one program opens, and nobody is asked. Said again, it is still one.
    await until(`${ai} leaves programs`, () => running().length === 0)
    const before = await asked(), left = (await status()).left
    assert.equal((await call('POST', '/v1/soon', { ai, system: 'Be short.' })).status, 204)
    await until(`${ai} is not opened`, () => running().length > 0)
    await wait(3000)
    const n = running().length
    await call('POST', '/v1/soon', { ai, system: 'Be short.' })
    await wait(1500)
    assert.equal(running().length, n, 'said twice, there are two')
    assert.equal(await asked(), before, `${ai} was asked before there was a question`)
    assert.equal((await status()).left, left, 'it counted')
    const quick = await ask({ text: 'x <<slow>>', ai, system: 'Be short.' })
    console.log(`${ai}, opened ahead: first word ${Math.round(quick.first)} ms`)
    assert.equal(await asked(), before + 1)
    await until(`${ai} stays`, () => running().length === 0)

    // After an answer in a conversation the next one is expected. What was opened goes when the app is stopped.
    const one = await ask({ text: 'My number is 4711 <<say ok>>', ai, remember: true })
    await until(`${ai} does not wait for the next question`, () => running().length > 0)
    await wait(2500)
    const two = await ask({ text: 'Which? <<slow>>', ai, after: one.end.conversation })
    console.log(`${ai}, next in a conversation: first word ${Math.round(two.first)} ms`)
    await wait(4000)
    assert.ok(running().length > 0)
    await call('POST', '/v1/stop')
    await until(`${ai} waits after a stop`, () => running().length === 0)
  }
  if (!times) {
    // Two at most, whoever asks for them, and none when AnyOwl is gone.
    for (const key of [token, other]) { await call('POST', '/v1/soon', { ai: here[0] }, key); await wait(300) }
    await wait(1500)
    assert.ok(running().length > 0)
  }
} catch (e) { failed = e } finally {
  owl.kill('SIGTERM')
  await wait(3000)
  if (!times && !failed) {
    const list = win ? execFileSync('powershell', ['-NoProfile', '-c', 'Get-CimInstance Win32_Process | ForEach-Object { $_.CommandLine }'], { encoding: 'utf8' }) : execFileSync('ps', ['-eo', 'args'], { encoding: 'utf8' })
    const stay = list.split('\n').filter(l => l.includes(root) && !l.includes('standin') && !l.includes('soon.mjs'))
    if (stay.length) failed = new Error('something stays after AnyOwl: ' + stay.join('\n'))
  }
  standin.kill()
}
if (failed) { console.error(failed); process.exit(1) }
if (!times) console.log('Opened ahead, done at the last word, nothing left.')
process.exit(0)
