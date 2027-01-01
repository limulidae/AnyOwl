// What the buttons of the page do on a real computer: they install the official programs, bring them up to date in the way they were
// installed, and begin a sign-in. No account is used. On a computer that may be thrown away: node test/setup.mjs
import { execFileSync, spawn } from 'node:child_process'
import { mkdtempSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { setTimeout as wait } from 'node:timers/promises'

if (!process.env.CI) throw new Error('this is for a computer that may be thrown away')
const win = process.platform === 'win32', root = mkdtempSync(join(tmpdir(), 'AnyOwl-')), exe = join(root, win ? 'anyowl.exe' : 'anyowl')
const env = { ...process.env, ANYOWL_HOME: join(root, 'home'), ANYOWL_NO_BROWSER: '1', ANYOWL_NO_SAMPLES: '1' }
execFileSync('go', ['build', '-o', exe, '.'], { stdio: 'inherit' })
const run = (c, a) => execFileSync(c, a, { env, encoding: 'utf8', stdio: ['ignore', 'pipe', 'inherit'], shell: win && c !== exe })
const [base, ticket] = run(exe, ['page']).split('\n')[0].split('/#ticket=')
let key = ''
const ask = async (method, path, body) => {
  const r = await fetch(base + path, { method, headers: { 'Content-Type': 'application/json', 'X-Page-Key': key }, body: body && JSON.stringify(body) })
  if (!r.ok) throw new Error(`${path}: ${r.status} ${await r.text()}`)
  return r.status === 204 ? null : r.json()
}
key = (await ask('POST', '/ui/enter', { ticket })).key
const now = async id => (await ask('GET', '/ui/state?rev=-1')).ai.find(a => a.id === id)
const until = async (id, f, seconds = 300) => { for (let i = 0; i < seconds; i++) { const a = await now(id); if (f(a)) return a; await wait(1000) } throw new Error(`${id}: ${JSON.stringify((await now(id)).setup)}`) }
// An update that brought another version leaves nothing to say: its setup is gone then.
const press = async (id, what) => { await ask('POST', `/ui/ai/${id}/setup`, { what }); const a = await until(id, a => !a.setup || a.setup.over); return { ...a, setup: a.setup ?? {} } }
let failed = false
const step = async (name, f) => {
  const began = Date.now()
  try { console.log(`ok   ${name}: ${await f()} (${((Date.now() - began) / 1000).toFixed(1)} s)`) } catch (e) {
    // Copilot 1.0.129 itself does not start on a Mac with an Intel processor. AnyOwl says so, and that is all it can do.
    if (/^copilot/.test(name) && process.arch === 'x64' && process.platform === 'darwin') return console.log(`its maker's  ${name}: ${e.message}`)
    // GitHub answers only so many questions of one address in an hour, and these computers share theirs with others.
    if (/^copilot/.test(name) && /rate limit exceeded/.test(e.message)) return console.log(`GitHub's     ${name}: ${e.message}`)
    failed = true; console.log(`NOT  ${name}: ${e.message}`) }
}
const said = a => `${a.state.version} by ${a.updateBy || a.company}, ${a.setup.code || 'done'}${a.setup.said ? `: ${a.setup.said}` : ''}`

for (const id of ['antigravity', 'claude', 'codex', 'copilot', 'grok-build', 'opencode']) {
  await until(id, a => a.looked)
  await step(`${id}: Install`, async () => {
    const a = await press(id, 'install')
    if (a.setup.code || !a.state.found) throw new Error(said(a))
    return said(a)
  })
  await step(`${id}: Update when it is the newest`, async () => {
    const a = await press(id, 'update')
    if (a.setup.code && a.setup.code !== 'same') throw new Error(said(a))
    return said(a)
  })
}
for (const id of ['antigravity', 'claude', 'codex']) await step(`${id}: Sign in, and Cancel`, async () => {
  await ask('POST', `/ui/ai/${id}/setup`, { what: 'signin' })
  const a = await until(id, a => a.setup?.open || a.setup?.over, 60)
  if (!a.setup.open) throw new Error(JSON.stringify(a.setup))
  await ask('DELETE', `/ui/ai/${id}/setup`)
  await until(id, a => a.setup?.over, 20)
  return new URL(a.setup.open).host
})

// Older ones, from other places. Each is brought up to date where it came from, and nothing else is installed beside it.
const older = async (id, version, install, where) => step(`${id} ${version} from ${where}: Update`, async () => {
  install()
  await ask('POST', `/ui/ai/${id}/look`)
  const before = await now(id), copy = (before.state.copies ?? []).find(c => c.version === version)
  if (!copy) throw new Error('not found: ' + JSON.stringify(before.state.copies))
  await ask('PATCH', `/ui/ai/${id}`, { path: copy.path })
  let a = await press(id, 'update')
  if (a.state.version === version && a.setup.code !== 'same') throw new Error(said(a))
  if (a.updateBy !== where) throw new Error(`by ${a.updateBy}, not ${where}`)
  await ask('PATCH', `/ui/ai/${id}`, { path: '' })
  return said(a)
})
// npm runs what a package brings only for those it is told of, and Claude Code puts its program in place that way.
const oldClaude = () => run('npm', ['install', '-g', '--allow-scripts=@anthropic-ai/claude-code', '@anthropic-ai/claude-code@2.1.340'])
await older('claude', '2.1.340', oldClaude, 'npm')
await older('codex', '0.180.0', () => run('npm', ['install', '-g', '@openai/codex@0.180.0']), 'npm')
if (win) await step('claude: Update while it runs', async () => {
  oldClaude()
  await ask('POST', '/ui/ai/claude/look')
  const copy = (await now('claude')).state.copies.find(c => c.version === '2.1.340')
  await ask('PATCH', '/ui/ai/claude', { path: copy.path })
  const busy = spawn(copy.path, ['-p', '--input-format', 'stream-json', '--output-format', 'stream-json', '--verbose'], { env, stdio: ['pipe', 'ignore', 'ignore'] })
  await wait(4000)
  const a = await press('claude', 'update')
  const runs = busy.exitCode === null
  busy.kill()
  if (!runs) throw new Error('the session that was open is gone')
  if (a.setup.code === 'broken') throw new Error(said(a))
  return said(a)
})
run(exe, ['stop'])
process.exit(failed ? 1 : 0)
