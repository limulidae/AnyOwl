// An AnyOwl that is installed learns of a newer one, and updates itself when the button on its page is pressed. Two versions are made here,
// with a key that is made up, and what GitHub gives out comes from this computer. It changes the account it runs in, so it is for a computer
// that may be thrown away. node test/update.mjs, on a Mac also: node test/update.mjs brew, and on Windows: node
// test/update.mjs everyone, and node test/update.mjs no
import assert from 'node:assert/strict'
import { execFileSync, spawn } from 'node:child_process'
import { cpSync, existsSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { createServer } from 'node:http'
import { homedir, tmpdir } from 'node:os'
import { join, resolve } from 'node:path'
import { setTimeout as wait } from 'node:timers/promises'

if (!process.env.CI) throw new Error('this is for a computer that may be thrown away')
const win = process.platform === 'win32', mac = process.platform === 'darwin', brew = process.argv[2] === 'brew', no = process.argv[2] === 'no', everyone = no || process.argv[2] === 'everyone'
const os = win ? 'windows' : process.platform, arch = process.arch === 'x64' ? 'amd64' : 'arm64'
const env = { ...process.env, ANYOWL_FROM: resolve('dist'), ANYOWL_NO_BROWSER: '1', ANYOWL_NO_SAMPLES: '1', ANYOWL_OWL: '1', SIGNING_KEY: 'made up for this test, 0123456789 abcdefghijklmnopqrstuvwxyz' }
const run = (c, a, more) => execFileSync(c, a, { env, encoding: 'utf8', stdio: ['ignore', 'pipe', 'inherit'], timeout: 300_000, maxBuffer: 1 << 26, ...more })
const exe = everyone ? join(process.env.ProgramFiles, 'AnyOwl', 'anyowl.exe') : win ? join(process.env.LOCALAPPDATA, 'Programs', 'AnyOwl', 'anyowl.exe') : join(homedir(), '.local', 'bin', 'anyowl')
const until = async (what, f, seconds = 60) => {
  for (let i = 0; i < seconds * 4; i++) { const v = await f(); if (v) return v; await wait(250) }
  throw new Error('not within ' + seconds + ' seconds: ' + what)
}
const ok = words => console.log('ok   ' + words)

// The two versions, and what stands in for GitHub.
const was = '0.0.8', next = '0.0.9', out = mkdtempSync(join(tmpdir(), 'newer-'))
const asked = [], serve = new Map()
const github = createServer((q, r) => { asked.push(q); const b = serve.get(q.url); r.writeHead(b ? 200 : 404); r.end(b) })
await new Promise(go => github.listen(0, '127.0.0.1', go))
github.unref()
const at = `http://127.0.0.1:${github.address().port}`, own = 'github.com/limulidae/AnyOwl/internal/update.'
const FLAGS = `-X ${own}PublicKey=${run('go', ['run', './pack/sign', 'adapters-key']).trim()} -X ${own}NewsFrom=${at}/news.json -X ${own}FilesFrom=${at}/v -X ${own}From=${at}/adapters.json`
const make = version => {
  run('bash', ['pack/build.sh', version], { env: { ...env, FLAGS, TARGETS: brew ? 'darwin/amd64 darwin/arm64' : `${os}/${arch}` } })
  if (win) run('pwsh', ['-NoProfile', '-File', 'pack/windows/msi/make.ps1', version])
  if (brew) run('sh', ['pack/mac/make.sh', version])
}
make(next)
cpSync('dist', out, { recursive: true })
const said = readFileSync('pack/new.json', 'utf8')
const note = dir => {
  writeFileSync('pack/new.json', JSON.stringify({ version: next, en: 'It is better.', 'zh-TW': 'better' }))
  try { return run('go', ['run', './pack/sign', 'news', next, dir]) } finally { writeFileSync('pack/new.json', said) }
}
const news = note(out), file = win ? `AnyOwl-${process.arch}.msi` : `anyowl-${os}-${arch}.tar.gz`, there = `/v${next}/${file}`
make(was)

// An AI for the question that is on its way when the button is pressed.
run('go', ['build', '-o', join(out, 'standin.exe'), './test/standin'])
const ai = spawn(join(out, 'standin.exe'), ['127.0.0.1:11434', 'How long', '<<wait 6>> <<say Six seconds.>>'], { stdio: 'inherit', env: { ...process.env, MODELS: 'gemma-small' } })
process.on('exit', () => ai.kill())

const tap = 'anyowl/newer'
const cask = (version, zip) => {
  const f = join(run('brew', ['--repository', tap]).trim(), 'Casks', 'anyowl.rb')
  writeFileSync(f, run('sh', ['pack/mac/homebrew/make.sh', version, zip]).replace(/url ".*"/, `url "file://${zip}"`))
}
if (brew) {
  Object.assign(env, { HOMEBREW_NO_AUTO_UPDATE: '1', HOMEBREW_NO_ENV_HINTS: '1' })
  run('brew', ['tap-new', '--no-git', tap])
  mkdirSync(join(run('brew', ['--repository', tap]).trim(), 'Casks'), { recursive: true })
  run('sh', ['-c', `brew trust ${tap} 2>/dev/null || true`])
  cask(was, resolve('dist/AnyOwl-Mac.zip'))
  run('brew', ['install', `${tap}/anyowl`])
} else if (everyone) run('msiexec', ['/i', resolve('dist', file), '/qb-!', '/norestart', 'ALLUSERS=1'])
else if (win) run('powershell', ['-NoProfile', '-ExecutionPolicy', 'Bypass', '-Command', 'Get-Content -Raw install.ps1 | iex'])
else run('sh', ['install.sh'])

// The person's half, as the page does it.
let base, key, seen = ''
const ask = async (method, path, body, more = { 'X-Page-Key': key }) => {
  const r = await fetch(base + path, { method, headers: { 'Content-Type': 'application/json', Connection: 'close', ...more }, body: body && JSON.stringify(body) })
  if (!r.ok) throw new Error(`${path}: ${r.status} ${await r.text()}`)
  return r.status === 204 ? null : r.json()
}
const state = async () => {
  const s = await ask('GET', '/ui/state?rev=-1').catch(() => null), now = s ? `${s.version} ${JSON.stringify([s.renew && [s.renew.step, s.renew.done, s.renew.code, s.renew.said], s.renewed])}` : 'nobody answers'
  if (now !== seen) console.log('     ' + (seen = now))
  return s
}
const version = () => run(exe, ['version']).trim()
const settled = (also = () => true) => until('it says what became of it', async () => { const s = await state(); return s && (s.renewed || s.renew?.code) && also(s) ? s : null }, 200)
// Windows asks for an administrator, and gets a No. AnyOwl runs as it does for a person: without the rights of one.
const uac = 'HKLM:\\Software\\Microsoft\\Windows\\CurrentVersion\\Policies\\System'
const ps = line => run('pwsh', ['-NoProfile', '-Command', line]).trim()
const shot = name => process.env.PRINT_PICTURES && console.log(`PICTURE ${name}.png ${ps("Add-Type -AssemblyName System.Drawing, System.Windows.Forms; $b = [Windows.Forms.SystemInformation]::VirtualScreen; $i = New-Object Drawing.Bitmap $b.Width, $b.Height; [Drawing.Graphics]::FromImage($i).CopyFromScreen($b.Location, [Drawing.Point]::Empty, $b.Size); $m = New-Object IO.MemoryStream; $i.Save($m, 'png'); [Convert]::ToBase64String($m.ToArray())")}`)
// owl does something with the one beside the clock.
const owl = what => run('powershell', ['-NoProfile', '-ExecutionPolicy', 'Bypass', '-File', 'test/tray.ps1', what])
async function saidNo() {
  ps(`Set-ItemProperty ${uac} ConsentPromptBehaviorAdmin 2 -Type DWord; Set-ItemProperty ${uac} PromptOnSecureDesktop 0 -Type DWord`)
  run(exe, ['stop'])
  // The account of these computers has every right at all times, so Windows would ask nothing. Another one has AnyOwl here, as most people have
  // theirs: it may change the computer, and is asked first.
  const kept = join(homedir(), '.anyowl')
  ps(`$p = ConvertTo-SecureString ('a1-' + [guid]::NewGuid()) -AsPlainText -Force; New-LocalUser owl -Password $p | Out-Null; Add-LocalGroupMember Administrators owl; icacls '${kept}' /grant 'owl:(OI)(CI)F' /T | Out-Null; Start-Process cmd -Credential ([pscredential]::new('owl', $p)) -WorkingDirectory C:\\ -ArgumentList '/c set "ANYOWL_HOME=${kept}"&& set "ANYOWL_NO_BROWSER=1"&& set "ANYOWL_NO_SAMPLES=1"&& "${exe.replace('.exe', 'w.exe')}" run'`)
  await until('it runs as a person has it', state)
  serve.set(there, readFileSync(join(out, file)))
  await press()
  await until('Windows asks', async () => { await state(); return ps("@(Get-Process consent -ErrorAction SilentlyContinue).Count") !== '0' }, 90).catch(e => {
    shot('asks-not')
    console.log(ps(`Get-ItemProperty ${uac} | Format-List EnableLUA, ConsentPromptBehaviorAdmin, PromptOnSecureDesktop, FilterAdministratorToken; $env:USERNAME; Get-Process msiexec, consent, anyowl* -ErrorAction SilentlyContinue | Format-Table Id, SessionId, Name, Path; exit 0`))
    try { console.log(readFileSync(join(homedir(), '.anyowl', 'update.log'), 'utf8').slice(0, 3000)) } catch {}
    throw e
  })
  await wait(3000)
  shot('asks')
  // No program may press a button of that window. It ends here with the number that a press on No gives.
  console.log('     ' + ps(`Add-Type -Namespace T -Name T -MemberDefinition '[DllImport("kernel32.dll", SetLastError = true)] public static extern IntPtr OpenProcess(uint a, bool b, int c); [DllImport("kernel32.dll", SetLastError = true)] public static extern bool TerminateProcess(IntPtr h, uint c);'; [Diagnostics.Process]::EnterDebugMode(); Get-Process consent | ForEach-Object { [T.T]::TerminateProcess([T.T]::OpenProcess(1, $false, $_.Id), 1223) }`))
  const s = await settled(s => s.renew?.code !== 'cut')
  console.log('     ' + JSON.stringify(s.renew) + '\n' + readFileSync(join(homedir(), '.anyowl', 'update.log'), 'utf8').split(/\r?\n/).filter((l, i) => i < 5 || /elevat|consent|-- Error|1602|1625|1925|return value 3/i.test(l)).slice(0, 40).join('\n'))
  assert.deepEqual([s.renew.code, s.version], ['admin', was])
  ok('says that Windows got no Yes, and goes on as before')
}

await until('it runs', () => { try { return run(exe, ['status'], { stdio: ['ignore', 'pipe', 'ignore'] }).includes(' runs at ') } catch { return false } })
const [address, ticket] = run(exe, ['page']).split('\n')[0].split('/#ticket=')
base = address
key = (await ask('POST', '/ui/enter', { ticket }, {})).key
assert.equal((await state()).version, was)
const app = await ask('POST', '/ui/apps', { name: 'Notes' }), its = { Authorization: 'Bearer ' + app.token }
await ask('PATCH', '/ui/ai/claude', { model: 'sonnet' })
await ask('PATCH', '/ui/settings', { noWords: true, moveOn: true })
await until('the AI is ready', async () => (await state()).ai.find(a => a.id === 'ollama').ready)

assert.equal((await ask('POST', '/ui/adapters', {})).owl, false)
assert.equal((await state()).renew, null)
ok('says nothing while there is no newer version')
serve.set('/news.json', news)
assert.equal((await ask('POST', '/ui/adapters', {})).owl, true)
const { renew } = await state()
assert.deepEqual([renew.version, renew.new.en, renew.way, renew.step], [next, 'It is better.', brew ? 'brew' : win ? 'msi' : 'file', undefined])
await wait(1500)
assert.equal(asked.filter(q => q.url !== '/news.json' && q.url !== '/adapters.json').length, 0)
assert.equal((await state()).version, was)
ok('says that there is a newer one, and downloads nothing by itself')
if (win && process.env.PRINT_PICTURES) {
  ps('(New-Object -ComObject Shell.Application).MinimizeAll()')
  owl('menu')
  await wait(1500)
  shot('newer')
  ps("Add-Type -AssemblyName System.Windows.Forms; [Windows.Forms.SendKeys]::SendWait('{ESC}{ESC}')")
}
for (const q of asked) assert.deepEqual([q.headers['user-agent'], Object.keys(q.headers).filter(h => !['host', 'user-agent', 'accept-encoding', 'connection'].includes(h))], ['anyowl/' + was, []])
ok('tells nothing about the person: ' + JSON.stringify(asked.at(-1).headers))

const press = body => ask('POST', '/ui/renew', body ?? {})
if (!brew) {
  await press()
  assert.equal((await settled()).renew.code, 'offline')
  const right = readFileSync(join(out, file)), bent = Buffer.from(right)
  bent[bent.length >> 1] ^= 1
  serve.set(there, bent)
  await press()
  assert.equal((await until('it says no', async () => { const s = await state(); return s?.renew?.code === 'odd' && s })).version, was)
  assert.equal(existsSync(join(homedir(), '.anyowl', 'update')), false)
  ok('does not open a file that was changed, and goes on')
  // One that is signed and cannot be installed.
  const bad = mkdtempSync(join(tmpdir(), 'bad-'))
  writeFileSync(join(bad, file), 'this is no program')
  serve.set('/news.json', note(bad).replace(/\n$/, ''))
  serve.set(there, readFileSync(join(bad, file)))
  rmSync(join(homedir(), '.anyowl', 'news.json'))
  assert.equal((await ask('POST', '/ui/adapters', {})).owl, true)
  await press()
  const s = await until('it says that it failed', async () => { const s = await state(); return s?.renew?.code === 'failed' && s }, 90)
  assert.equal(s.version, was)
  if (win) assert.match(s.renew.said, /1620/)
  ok('goes on as before when the new one cannot be installed, and says why: ' + (s.renew.said || s.renew.code))
  await press({ seen: true })
  assert.equal((await state()).renew.code, undefined)
  serve.set('/news.json', news)
  serve.set(there, right.subarray(0, 9999))
  rmSync(join(homedir(), '.anyowl', 'news.json'))
  assert.equal((await ask('POST', '/ui/adapters', {})).owl, true)
  await press()
  await until('it says that not all of it came', async () => (await state())?.renew?.code === 'cut')
  assert.match(readFileSync(join(homedir(), '.anyowl', 'update.log'), 'utf8'), /the download ended before its end/)
  ok('says when not all of it came')
  if (win && !everyone) {
    // Another program holds a file of AnyOwl open, as a backup does.
    const holds = spawn('pwsh', ['-NoProfile', '-Command', `$f = [IO.File]::Open('${exe}', 'Open', 'Read', 'Read'); 'open'; Start-Sleep 600`])
    await new Promise(go => holds.stdout.once('data', go))
    serve.set(there, right)
    await press()
    const s = await settled(s => s.renew?.code !== 'cut')
    holds.kill()
    console.log('     ' + JSON.stringify(s.renew))
    assert.deepEqual([s.renew.code, s.version, /PowerShell|pwsh/i.test(s.renew.by)], ['held', was, true])
    ok('names the program that uses a file of AnyOwl, and goes on: ' + s.renew.by)
  }
  if (no) {
    await saidNo()
    process.exit(0) // With a Yes it goes on as in "everyone".
  }
  serve.set(there, right)
  assert.equal((await ask('POST', '/ui/adapters', {})).owl, true)
} else {
  await press()
  const s = await settled()
  assert.equal(s.renew.code, 'same')
  ok('says so when Homebrew does not have it yet')
  await press({ seen: true })
  cask(next, join(out, 'AnyOwl-Mac.zip'))
}

// AnyOwl runs, an app is connected, and its question is on its way.
const answer = ask('POST', '/v1/ask', { text: 'How long does it take?', ai: 'ollama' }, its).catch(e => ({ text: e.message }))
await until('the question is on its way', async () => (await state()).going.length)
const began = Date.now()
await press()
await press() // Pressed twice, it is done once.
assert.equal((await answer).text, 'Six seconds.')
ok('lets the question that is on its way come to its end first')
const now = await settled()
if (win) { // What stood in its way, also when a second try went well.
  const log = join(homedir(), '.anyowl', 'update', file + '.log')
  const lines = existsSync(log) ? readFileSync(log, 'utf16le').split(/\r?\n/) : []
  const at = lines.findIndex(l => /-- Error \d|[Rr]eturn value 3/.test(l))
  console.log(`     what Windows wrote down: ${lines.length} lines`)
  if (at >= 0) console.log(lines.slice(Math.max(0, at - 60), at + 8).join('\n'))
}
assert.deepEqual([now.version, now.renewed, now.renew], [next, next, null])
assert.equal(version(), 'anyowl ' + next)
if (win || mac) { // The owl beside the clock came along, and the old one did not stay.
  const owls = () => win ? owl('count').split(/\r?\n/)[0] : run('sh', ['-c', 'pgrep -f "AnyOwl owl" | wc -l']).trim()
  await until('there is one owl', () => owls() === '1', 20)
  ok('shows one owl, that of the new one')
}
ok(`is updated by one press, in ${Math.round((Date.now() - began) / 1000)} s, and says that ${next} runs`)
assert.deepEqual([now.settings.moveOn, now.settings.noWords, now.ai.find(a => a.id === 'claude').model, now.apps.filter(a => !a.sample).map(a => a.name)], [true, true, 'sonnet', ['Notes']])
await until('the AI is ready again', async () => (await state()).ai.find(a => a.id === 'ollama').ready)
assert.equal((await ask('POST', '/v1/ask', { text: 'How long does it take?', ai: 'ollama' }, its)).text, 'Six seconds.')
ok('keeps the settings and the app, which gets its next answer with the key that it had, and the page stays signed in')
await press({ seen: true })
assert.equal((await state()).renewed, '')
if (win) {
  const list = run('pwsh', ['-NoProfile', '-Command', "foreach ($r in 'HKCU', 'HKLM') { Get-ItemProperty \"${r}:\\Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall\\*\" -ErrorAction SilentlyContinue | Where-Object DisplayName -eq 'AnyOwl' | ForEach-Object DisplayVersion }; exit 0"]).trim()
  assert.equal(list, next)
  ok('is in the list of Windows once: ' + list)
}
if (brew) {
  assert.match(run('brew', ['list', '--cask', '--versions', 'anyowl']), new RegExp(next))
  ok('is known to Homebrew as ' + next)
}
if (!win) {
  // The system starts the new one from now on.
  run(exe, ['stop'])
  if (mac) run('launchctl', ['kickstart', `gui/${process.getuid()}/dev.anyowl`])
  else run('systemctl', ['--user', 'start', 'anyowl'])
  assert.equal((await until('it runs again', state)).version, next)
  ok('starts as the new one when the system starts it')
}
await ask('PATCH', '/ui/settings', { noFetch: true })
if (brew) run('brew', ['uninstall', '--zap', 'anyowl'])
else run(exe, ['uninstall', '--all'])
await until('it is gone', () => !existsSync(exe), 90)
ok('and is taken out')
process.exit(0)
