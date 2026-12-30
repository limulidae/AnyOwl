// The owl beside the clock of a real Windows, or in the menu bar of a real Mac: it is there while AnyOwl runs, shows how things are, its menu
// does what it says, and there is never a second one. It changes the account it runs in, so it is for a computer that may be thrown away.
// node test/tray.mjs. With PRINT_PICTURES, what is on the screen is written into the log.
import assert from 'node:assert/strict'
import { execFileSync, spawn } from 'node:child_process'
import { existsSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { createServer } from 'node:http'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { setTimeout as wait } from 'node:timers/promises'

if (!process.env.CI) throw new Error('this is for a computer that may be thrown away')
const win = process.platform === 'win32'
const root = mkdtempSync(join(tmpdir(), 'owl-')), home = join(root, 'home'), exe = join(root, 'bin', win ? 'anyowlw.exe' : 'anyowl')
const env = { ...process.env, ANYOWL_HOME: home, ANYOWL_NO_BROWSER: '1', ANYOWL_OWL: '1', SIGNING_KEY: 'made up for this test, 0123456789 abcdefghijklmnopqrstuvwxyz' }
const run = (c, a, more) => execFileSync(c, a, { env, encoding: 'utf8', stdio: ['ignore', 'pipe', 'inherit'], timeout: 120_000, maxBuffer: 1 << 26, ...more })
const until = async (what, f, seconds = 30) => {
  for (let i = 0; i < seconds * 4; i++) { const v = await f(); if (v) return v; await wait(250) }
  throw new Error('not within ' + seconds + ' seconds: ' + what)
}
let failed = false
const ok = words => console.log('ok   ' + words)
const step = async (name, f) => { try { const more = await f(); ok(name + (more ? ': ' + more : '')) } catch (e) { failed = true; console.log(`NOT  ${name}: ${e.message}`); await picture('failed-' + name.replace(/\W+/g, '-')) } }

const ps = line => run('powershell', ['-NoProfile', '-ExecutionPolicy', 'Bypass', '-Command', line]).trim()
const bar = (...what) => { for (let n = 1; ; n++) try { return look(...what) } catch (e) { if (n > 2) throw e; console.log(`     again, since ${what[0]} failed`) } } // The place behind the arrow may shut by itself.
const look = (...what) => run('powershell', ['-NoProfile', '-ExecutionPolicy', 'Bypass', '-File', 'test/tray.ps1', ...what]).trim()
// On a Mac the pointer goes where the owl says that it is.
const script = `ObjC.import('CoreGraphics')
function run([what, name]) {
  const bar = Application('System Events').processes.whose({ name: { _contains: 'nyOwl' } })[0].menuBars
  const it = bar[bar.length - 1].menuBarItems[0], [x, y] = it.position(), [w, h] = it.size()
  const press = (x, y, kinds, button) => { for (const k of kinds) { $.CGEventPost(0, $.CGEventCreateMouseEvent(null, k, { x, y }, button)); delay(.15) } }
  if (what === 'where') return [x, y, w, h].join(',')
  if (what === 'press') press(x + w / 2, y + h / 2, [5, 1, 2], 0)
  if (what === 'menu') press(x + w / 2, y + h / 2, [5, 3, 4], 1)
  if (what === 'choose') {
    const all = it.menus[0].menuItems, names = all.name()
    const i = names.indexOf(name), said = names.map((n, k) => '[' + n + '] ' + all[k].enabled()).join('\\n')
    if (i >= 0) { const [ix, iy] = all[i].position(), [iw, ih] = all[i].size(); press(ix + iw / 2, iy + ih / 2, all[i].menus.length ? [5] : [5, 1, 2], 0) }
    return said
  }
}`
const mac = (...what) => run('osascript', ['-l', 'JavaScript', '-e', script, ...what]).trim()
const hand = (...what) => win ? bar(...what) : mac(...what)
async function picture(name) {
  if (!process.env.PRINT_PICTURES) return
  let b
  if (win) b = ps("Add-Type -AssemblyName System.Drawing, System.Windows.Forms; Add-Type -Namespace W -Name D -MemberDefinition '[DllImport(\"user32.dll\")] public static extern bool SetProcessDpiAwarenessContext(IntPtr h);'; [W.D]::SetProcessDpiAwarenessContext([IntPtr](-4)) | Out-Null; $b = [Windows.Forms.SystemInformation]::VirtualScreen; $i = New-Object Drawing.Bitmap $b.Width, $b.Height; [Drawing.Graphics]::FromImage($i).CopyFromScreen($b.Location, [Drawing.Point]::Empty, $b.Size); $m = New-Object IO.MemoryStream; $i.Save($m, 'png'); [Convert]::ToBase64String($m.ToArray())")
  else { run('screencapture', ['-x', join(root, 'p.png')]); b = readFileSync(join(root, 'p.png')).toString('base64') }
  for (const part of b.match(/.{1,60000}/g)) await new Promise(r => process.stdout.write(`PICTURE ${name}.png ${part}\n`, r))
}

// It asks nobody outside.
const github = createServer((q, r) => { r.writeHead(404); r.end() })
await new Promise(go => github.listen(0, '127.0.0.1', go))
github.unref()
const at = `http://127.0.0.1:${github.address().port}`, own = 'github.com/limulidae/AnyOwl/internal/'
const FLAGS = `-X ${own}update.PublicKey=${run('go', ['run', './pack/sign', 'adapters-key']).trim()} -X ${own}update.NewsFrom=${at}/news.json -X ${own}update.From=${at}/adapters.json -X ${own}keep.Version=0.0.8`
run('go', ['build', '-ldflags', FLAGS + (win ? ' -H windowsgui' : ''), '-o', exe, '.'])
run('go', ['build', '-o', join(root, 'standin.exe'), './test/standin'])
const ai = spawn(join(root, 'standin.exe'), ['127.0.0.1:11434', 'How long', '<<wait 25>> <<say Long.>>'], { stdio: 'inherit', env: { ...process.env, MODELS: 'gemma-small' } })
process.on('exit', () => ai.kill())

let base, key, pid
const ask = async (method, path, body, more = { 'X-Page-Key': key }) => {
  const r = await fetch(base + path, { method, headers: { 'Content-Type': 'application/json', Connection: 'close', ...more }, body: body && JSON.stringify(body) })
  if (!r.ok) throw new Error(`${path}: ${r.status} ${await r.text()}`)
  return r.status === 204 ? null : r.json()
}
const state = () => ask('GET', '/ui/state?rev=-1').catch(() => null)
async function start() {
  spawn(exe, ['run'], { env, detached: true, stdio: 'ignore' }).unref()
  const h = await until('it runs', async () => { try { const h = JSON.parse(readFileSync(join(home, 'daemon.json'))); return h.pid !== pid && h } catch { return null } })
  pid = h.pid
  base = 'http://127.0.0.1:' + h.port
  const command = readFileSync(join(home, 'command.key'), 'utf8').trim()
  const { ticket } = await until('it answers', () => ask('POST', '/command/ticket', {}, { 'X-Command-Key': command }).catch(() => null))
  key = (await ask('POST', '/ui/enter', { ticket }, {})).key
}
const stop = async () => { await ask('POST', '/command/stop', null, { 'X-Command-Key': readFileSync(join(home, 'command.key'), 'utf8').trim() }); await until('it has stopped', () => !existsSync(join(home, 'daemon.json'))); await wait(1500) }

// owls is how many there are, and what they say. A Mac tells it by the second AnyOwl, which has one owl and ends with it.
const owls = () => {
  if (win) { const [n, ...say] = bar('count').split(/\r?\n/); return { n: +n, say } }
  const all = run('sh', ['-c', 'pgrep -fl "(AnyOwl|anyowl) owl" || true']).trim().split('\n').filter(Boolean)
  return { n: all.length, say: all }
}
const one = async (n = 1) => { let o; await until(`${n} owls`, () => (o = owls()).n === n, 20).catch(e => { throw new Error(e.message + ', but ' + JSON.stringify(o)) }); return o.say.join(', ') }

const words = lang => { const w = JSON.parse(readFileSync(`internal/web/page/words/${lang}.json`, 'utf8')).page; return (key, put = {}) => w[key].replace(/\{(\w+)\}/g, (_, k) => put[k]) }
let say = words('en')
// menu opens it, takes a picture, and chooses something.
async function menu(name, choose) {
  hand('menu')
  await wait(1200)
  if (name) await picture(name)
  const all = hand('choose', choose ?? 'nothing').split(/\r?\n/)
  await wait(700)
  return all
}
const shut = async () => { if (win) ps("Add-Type -AssemblyName System.Windows.Forms; [Windows.Forms.SendKeys]::SendWait('{ESC}{ESC}')"); else run('osascript', ['-e', 'tell application "System Events" to key code 53', '-e', 'tell application "System Events" to key code 53']); await wait(500) }
const dark = on => {
  if (win) ps(`$k = 'HKCU:\\Software\\Microsoft\\Windows\\CurrentVersion\\Themes\\Personalize'; Set-ItemProperty $k SystemUsesLightTheme ${on ? 0 : 1} -Type DWord; Set-ItemProperty $k AppsUseLightTheme ${on ? 0 : 1} -Type DWord; Add-Type -Namespace W -Name M -MemberDefinition '[DllImport("user32.dll", CharSet = CharSet.Unicode)] public static extern IntPtr SendMessageTimeoutW(IntPtr h, uint m, IntPtr a, string b, uint f, uint t, out IntPtr r);'; $r = [IntPtr]::Zero; [W.M]::SendMessageTimeoutW([IntPtr]0xffff, 0x1a, 0, 'ImmersiveColorSet', 2, 3000, [ref]$r) | Out-Null`)
  else run('osascript', ['-e', `tell application "System Events" to tell appearance preferences to set dark mode to ${on}`])
}
// see shows the owl in every state it can have.
async function see(name) {
  const at = async (what, tip) => { await step(`${name}: ${what}`, async () => { if (win) await until('it says so', () => owls().say.some(s => s.includes(tip) || s.startsWith('(older')), 12); else await wait(2500) }); if (win) hand('move'); await wait(800); await picture(`${name}-${what}`) }
  await at('here', say('tray.here'))
  await ask('PATCH', '/ui/settings', { paused: true })
  await at('paused', say('home.paused'))
  await ask('PATCH', '/ui/settings', { paused: false })
  const answer = ask('POST', '/v1/ask', { text: 'How long does it take?', ai: 'ollama' }, its).catch(() => null)
  await at('asking', say('home.asked', { ai: 'Ollama', app: 'Notes' }))
  await ask('POST', '/ui/stop', { app: app.id })
  await answer
  await ask('POST', '/v1/connect', { app: 'Recipe box', about: '', needs: {} }, {})
  await at('needs', say('link.title', { app: 'Recipe box' }))
  for (const l of (await state()).links) await ask('POST', '/ui/links/' + l.id, { yes: false })
}

console.log(win ? ps('(Get-CimInstance Win32_OperatingSystem).Caption') : run('sw_vers', []).trim().replace(/\s+/g, ' '))
if (win) { console.log(bar('screen', '1920 1080 0')); await wait(4000); await picture('0-screen'); await step('Windows says what is in its taskbar', () => bar('names')); dark(false); ps("Get-Process | Where-Object MainWindowTitle -eq 'System Control Panel Applet' | Stop-Process -Force; (New-Object -ComObject Shell.Application).MinimizeAll()") }
await start()
await step('there is an owl while AnyOwl runs', () => one())
const app = await ask('POST', '/ui/apps', { name: 'Notes' }), its = { Authorization: 'Bearer ' + app.token }
await until('the AI is ready', async () => (await state())?.ai.find(a => a.id === 'ollama').ready)
await see('1-en-light')
await step('its menu pauses everything', async () => {
  const all = await menu('2-en-light-menu', say('pause_all'))
  await until('all is paused', async () => (await state()).settings.paused, 8)
  return all.join(' ')
})
await step('and goes on again', async () => {
  await wait(1500)
  await menu('2-en-light-menu-paused', say('go_on'))
  await until('it goes on', async () => !(await state()).settings.paused, 8)
})
dark(true)
await wait(2500)
await see('3-en-dark')
await step('its menu says what it means to quit', async () => { const all = await menu('', say('tray.quit')); await wait(1000); await picture('4-en-dark-quit'); return all.at(-1) })
await shut()
if (win) {
  await step('it comes back when Explorer begins anew', async () => {
    ps('Stop-Process -Name explorer -Force; Start-Sleep 3; if (-not (Get-Process explorer -ErrorAction SilentlyContinue)) { Start-Process explorer }; Start-Sleep 6')
    return one()
  })
}
if (win) {
  await step('it is sharp when all is bigger', async () => {
    const said = bar('screen', '1920 1080 3')
    await wait(6000)
    const at = await one()
    hand('move'); await wait(1500)
    await picture('4-bigger')
    await menu('4-bigger-menu'); await shut()
    bar('screen', '1920 1080 0'); await wait(6000)
    return said + '; ' + at
  })
}
await stop()
await step('it goes with AnyOwl', () => one(0))
await picture('5-stopped')
await start()
await step('and comes back with it', () => one())
process.kill(pid)
await wait(1000)
await start()
await step('there is one after AnyOwl was ended by force', () => one())
await step('it can be switched off, and on again', async () => { await ask('PATCH', '/ui/settings', { noOwl: true }); await one(0); await ask('PATCH', '/ui/settings', { noOwl: false }); return one() })
await stop()

if (!win) { // A Mac tells of a newer version however AnyOwl came there. On Windows, test/update.mjs sees it.
  const files = join(root, 'newer'), said = readFileSync('pack/new.json', 'utf8')
  mkdirSync(files)
  writeFileSync(join(files, 'anyowl.tar.gz'), 'only for a picture')
  writeFileSync('pack/new.json', JSON.stringify({ version: '0.0.9', en: 'It is better.' }))
  try { writeFileSync(join(home, 'news.json'), run('go', ['run', './pack/sign', 'news', '0.0.9', files])) } finally { writeFileSync('pack/new.json', said) }
  await start()
  await step('it says that there is a newer version', async () => { await one(); await wait(2500); const all = await menu('5-en-dark-newer'); await shut(); return all.join(' ') })
  await stop()
  rmSync(join(home, 'news.json'))
}

// The owl speaks the language of the computer. A press on it opens the page, in a browser that is let in.
if (win) run('go', ['build', '-ldflags', `${FLAGS} -H windowsgui -X ${own}boot.speaks=zh-TW`, '-o', exe, '.'])
else run('defaults', ['write', '-g', 'AppleLanguages', '-array', 'zh-Hant-TW', 'en-US'])
say = words('zh-TW')
delete env.ANYOWL_NO_BROWSER
await start()
await one()
await wait(1500)
await step('it speaks Chinese', async () => { const all = await menu('6-zh-dark-menu', say('tray.quit')); await wait(1000); await picture('6-zh-dark-quit'); await shut(); assert.ok(all.some(s => s.includes(say('home.wake'))), all.join(' ')); return all.length + ' lines' })
dark(false)
await step('a press opens the page', async () => {
  const known = () => readFileSync(join(home, 'browsers'), 'utf8').trim().split('\n').length, before = known()
  await wait(1500)
  hand('press')
  await until('a browser is let in', () => known() > before, 45)
  await wait(7000)
  await picture('7-zh-light-page')
})
if (!win) { // What else the system says of it.
  run('sh', ['-c', 'open "x-apple.systempreferences:com.apple.ControlCenter-Settings.extension"; sleep 8'])
  await picture('8-settings')
  run('sh', ['-c', 'pkill -x "System Settings"; pkill -x Safari; sleep 2'])
}
await step('Quit now ends AnyOwl', async () => {
  // The menu below another one: by its own keys, as a person without a mouse does.
  hand('menu')
  await wait(1000)
  if (win) ps("Add-Type -AssemblyName System.Windows.Forms; [Windows.Forms.SendKeys]::SendWait('{UP}{RIGHT}'); Start-Sleep 1; [Windows.Forms.SendKeys]::SendWait('{UP}{ENTER}')")
  else for (const k of [126, 124, 126, 36]) { run('osascript', ['-e', `tell application "System Events" to key code ${k}`]); await wait(600) }
  await until('it has stopped', () => !existsSync(join(home, 'daemon.json')), 15)
  return one(0)
})
if (!failed) console.log('The owl does what it says.')
process.exit(failed ? 1 : 0)
