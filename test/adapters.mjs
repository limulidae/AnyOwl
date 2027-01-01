// An AnyOwl that is installed gets new adapters, and nothing else, without a new AnyOwl. The programs are those that are out, as people
// downloaded them: in each, only the address that it asks and the key that it knows are replaced, by others that are as long. What GitHub
// gives out comes from this computer. node test/adapters.mjs <bundle> <version that is out…>, on a computer that may be thrown away.
// GIVEN=1 replaces nothing: they fetch what GitHub really gives out now.
// REAL=1 leaves out the program that is made up, and looks what becomes of the real Grok Build on this computer.
import assert from 'node:assert/strict'
import { execFileSync, spawn } from 'node:child_process'
import { chmodSync, existsSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { createServer } from 'node:http'
import { tmpdir } from 'node:os'
import { join, resolve } from 'node:path'
import { setTimeout as wait } from 'node:timers/promises'

const [, , file, ...out] = process.argv
const win = process.platform === 'win32', mac = process.platform === 'darwin', arch = process.arch === 'x64' ? 'amd64' : 'arm64'
const dir = mkdtempSync(join(tmpdir(), 'adapters-')), root = 'github.com/limulidae/AnyOwl/internal/update.'
const run = (c, a, more) => execFileSync(c, a, { encoding: 'utf8', stdio: ['ignore', 'pipe', 'inherit'], maxBuffer: 1 << 28, ...more })
const ok = words => console.log('ok   ' + words)
const until = async (what, f, seconds = 60) => {
  for (let i = 0; i < seconds * 4; i++) { const v = await f().catch(() => null); if (v) return v; await wait(250) }
  throw new Error(`not within ${seconds} seconds: ${what}`)
}

const keys = { ours: 'made up for this test, 0123456789 abcdefghijklmnopqrstuvwxyz', stranger: 'somebody else made this up, 9876543210 zyxwvutsrqponmlk' }
const sign = (b, who = 'ours') => run('go', ['run', './pack/sign', 'adapters'], { stdio: ['pipe', 'pipe', 'inherit'], input: JSON.stringify(b), env: { ...process.env, SIGNING_KEY: keys[who] } })
const known = process.env.GIVEN ? '' : run('go', ['run', './pack/sign', 'adapters-key'], { env: { ...process.env, SIGNING_KEY: keys.ours } }).trim()

// What GitHub would give out.
let serve = null, asked = 0
const github = createServer((q, r) => { asked++; r.writeHead(serve === null ? 404 : 200); r.end(serve ?? '') })
await new Promise(go => github.listen(0, '127.0.0.1', go))
github.unref()
const at = `http://127.0.0.1:${github.address().port}/`

// A program that no AnyOwl knows yet, and an adapter for it.
const real = JSON.parse(readFileSync(file, 'utf8')), made = join(dir, 'made up')
if (!process.env.REAL && !process.env.GIVEN) {
  mkdirSync(made)
  writeFileSync(join(dir, 'grok.go'), `package main
import ("fmt"; "os"; "strings")
func main() {
	switch a := strings.Join(os.Args[1:], " "); a {
	case "--version": fmt.Println("grok 99.0.1 (made up)")
	case "models": fmt.Println("Default model: x")
	default: os.Exit(1)
	}
}`)
  run('go', ['build', '-o', join(made, win ? 'grok.exe' : 'grok'), join(dir, 'grok.go')])
}
const with99 = (serial, more = a => a) => {
  const add = (all = []) => {
    const a = structuredClone(all.filter(a => a.ai === 'grok-build').at(-1))
    if (!a) return all
    a.program.from = '99.0.1'
    a.program.tested = ['99.0.1']
    return [...all, more(a)]
  }
  return { ...real, serial, adapters: add(real.adapters), newer: add(real.newer) }
}

const get = v => {
  const to = join(dir, v), exe = join(to, win ? 'anyowl.exe' : 'anyowl')
  mkdirSync(to)
  if (v === 'now') {
    run('go', ['build', '-ldflags', `-X ${root}PublicKey=${known} -X ${root}From=${at}`, '-o', exe, '.'])
    return exe
  }
  const from = `https://github.com/limulidae/AnyOwl/releases/download/${v}/`, name = win ? `AnyOwl-${process.arch}.msi` : `anyowl-${process.platform}-${arch}.tar.gz`
  run('curl', ['-fsSL', '--retry', '3', '-o', join(to, name), from + name])
  let had = exe
  if (win) {
    run('msiexec', ['/a', join(to, name), '/qn', `TARGETDIR=${join(to, 'files')}`])
    had = run('powershell', ['-NoProfile', '-Command', `(Get-ChildItem -Recurse '${join(to, 'files')}' -Filter anyowl.exe | Select-Object -First 1).FullName`]).trim()
  } else run('tar', ['-xzf', join(to, name), '-C', to])
  const b = readFileSync(had)
  if (process.env.GIVEN) return had
  const put = (old, now) => {
    const i = b.indexOf(old)
    assert(i > 0 && b.indexOf(old, i + 1) < 0, `${v} holds this once: ${old}`)
    b.write(now.padEnd(old.length, 'x'), i, 'latin1')
  }
  const code = run('git', ['show', `${v}:internal/update/update.go`], { stdio: ['ignore', 'pipe', 'ignore'] })
  put(code.match(/^var PublicKey = "(.*)"$/m)[1], known)
  put(code.match(/^var From = "(.*)"$/m)[1], at)
  writeFileSync(exe, b)
  chmodSync(exe, 0o755)
  if (mac) run('codesign', ['--force', '--sign', '-', exe])
  assert.equal(run(exe, ['version']).trim(), 'anyowl ' + v.slice(1))
  return exe
}

for (const v of process.env.GIVEN ? out : [...out, 'now']) {
  console.log(`--- AnyOwl ${v}`)
  const exe = get(v), home = join(dir, v + ' home'), sep = win ? ';' : ':'
  const env = { ...process.env, ANYOWL_HOME: home, ANYOWL_NO_BROWSER: '1', ANYOWL_NO_SAMPLES: '1', ...(!process.env.REAL && { PATH: made + sep + process.env.PATH, Path: undefined }) }
  let base, key, child
  const ask = async (method, path, body, more = { 'X-Page-Key': key }) => {
    const r = await fetch(base + path, { method, headers: { 'Content-Type': 'application/json', Connection: 'close', ...more }, body: body && JSON.stringify(body) })
    return { status: r.status, ...(r.status === 200 && await r.json()) }
  }
  const begin = async () => {
    child = spawn(exe, ['run'], { env, stdio: 'inherit' })
    const page = await until('it runs', async () => run(exe, ['page'], { env, stdio: ['ignore', 'pipe', 'ignore'] }))
    const [address, ticket] = page.split('\n')[0].split('/#ticket=')
    base = address
    key = (await ask('POST', '/ui/enter', { ticket }, {})).key
  }
  const end = async () => { const gone = new Promise(go => child.on('exit', go)); run(exe, ['stop'], { env }); await gone }
  const state = () => ask('GET', '/ui/state?rev=-1')
  // What AnyOwl knows of the program, once it has looked.
  const program = async () => { const a = (await until('it looked', async () => { const a = (await state()).ai.find(a => a.id === 'grok-build'); return a.looked && a }, 90)).state; return a.trouble?.code ?? a.adapter }
  const look = async () => { const r = await ask('POST', '/ui/adapters', {}); await wait(300); return r.status === 200 ? r.new : r.status }
  const number = async () => (await state()).adapters.serial

  await begin()
  if (process.env.GIVEN) {
    await until('it takes what is given out now', async () => { await look(); return await number() === real.serial }, 60)
    ok(`it takes number ${real.serial}`)
    await end()
    continue
  }
  if (process.env.REAL) {
    const say = async () => { const a = (await until('it looked', async () => { const a = (await state()).ai.find(a => a.id === 'grok-build'); return a.looked && a }, 90)).state; return JSON.stringify([a.version, a.trouble, a.adapter, a.fit, a.signedIn]) }
    console.log('     before: ' + await say())
    serve = sign(real)
    assert.equal(await look(), true)
    console.log('     after:  ' + await say() + ' ' + run(exe, ['status'], { env }).split('\n').find(l => /Grok/.test(l)))
    await end()
    continue
  }

  serve = null
  assert.equal(await look(), false)
  assert.equal(await program(), 'ai_too_new')
  ok('there is nothing yet, and it does not know the new program')

  const right = sign(with99(7)), bent = (s, i) => s.slice(0, i) + (s[i] === 'A' ? 'B' : 'A') + s.slice(i + 1)
  const wrong = {
    'an empty file': '', 'no bundle': '<html>', 'half of it': right.slice(0, right.length >> 1), 'one letter changed': bent(right, right.length >> 1),
    'one letter of the signature changed': bent(right, right.lastIndexOf('"signature"') + 20),
    'signed by somebody else': sign(with99(7), 'stranger'),
    'no signature': JSON.stringify({ bundle: JSON.parse(right).bundle, signature: '' }),
  }
  for (const [what, b] of Object.entries(wrong)) {
    serve = b
    assert.equal(await look(), 502, what)
    assert.deepEqual([await number(), await program()], [0, 'ai_too_new'], what)
  }
  ok('it takes none of these: ' + Object.keys(wrong).join(', '))

  serve = right
  assert.equal(await look(), true)
  assert.deepEqual([await number(), await program()], [7, '99.0.1'])
  ok('it takes the right one, and knows the new program at once')
  assert.equal(await look(), false)
  serve = sign(with99(6))
  assert.equal(await look(), 502)
  assert.equal(await number(), 7)
  serve = wrong['one letter changed']
  assert.equal(await look(), 502)
  assert.deepEqual([await number(), await program()], [7, '99.0.1'])
  ok('it takes no older one, and keeps what it has when a wrong one comes')

  await end()
  await begin()
  assert.deepEqual([await number(), await program()], [7, '99.0.1'])
  ok('it still has it after a restart')
  await ask('POST', '/ui/adapters', { back: true })
  assert.deepEqual([await number(), await program()], [0, 'ai_too_new'])
  await end()
  await begin()
  assert.deepEqual([await number(), await program(), (await state()).adapters.back], [0, 'ai_too_new', true])
  ok('it goes back to what it came with when the person says so, and stays there')
  serve = sign(with99(6))
  assert.equal(await look(), 502)
  serve = right
  assert.equal(await look(), true)
  assert.equal(await program(), '99.0.1')
  ok('it takes it again when the person looks again')

  // The same versions with something else in it: this needs what pack/adapters does for those that are out.
  serve = sign(with99(8, a => { a.program.tested.push('99.0.1'); a.signedIn = { run: ['models'], has: ['nobody'] }; return a }))
  assert.equal(await look(), true)
  await program()
  assert.equal((await state()).ai.find(a => a.id === 'grok-build').state.signedIn, false)
  ok('a changed adapter for the same versions is used at once')

  // One that needs a newer AnyOwl stands apart, and does not stop the others.
  serve = sign({ ...with99(9), adapters: real.adapters, newer: [...real.newer ?? [], { ...with99(9).adapters.at(-1), wings: 2 }] })
  assert.equal(await look(), true)
  assert.deepEqual([await number(), await program()], [9, 'ai_too_new'])
  ok('one that needs a newer AnyOwl is left out, and the others come')

  // To go back for everyone: the old content, with a higher number.
  serve = sign({ ...real, serial: 10 })
  assert.equal(await look(), true)
  assert.deepEqual([await number(), await program()], [10, 'ai_too_new'])
  ok('we can take one back for everyone')
  await end()

  // By itself, two minutes after it started, and nobody presses anything.
  if (existsSync(join(home, 'adapters.json'))) rmSync(join(home, 'adapters.json'))
  serve = right
  await begin()
  asked = 0
  await until('it looks by itself', async () => await number() === 7, 150)
  assert.equal(await program(), '99.0.1')
  ok('it finds it by itself')
  await end()
}
rmSync(dir, { recursive: true, force: true, maxRetries: 5 })
process.exit(0)
