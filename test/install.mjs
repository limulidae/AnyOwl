// Installs what build.sh makes, with the install line a person uses, on a computer that may be thrown away: it changes the account it
// runs in. node test/install.mjs
import { execFileSync, spawnSync } from 'node:child_process'
import { createHash } from 'node:crypto'
import { existsSync, readFileSync, writeFileSync } from 'node:fs'
import { createServer } from 'node:http'
import { homedir } from 'node:os'
import { join, resolve } from 'node:path'
import { setTimeout as wait } from 'node:timers/promises'

if (!process.env.CI) throw new Error('this is for a computer that may be thrown away')
const win = process.platform === 'win32', mac = process.platform === 'darwin'
const os = win ? 'windows' : process.platform
const arch = process.arch === 'x64' ? 'amd64' : 'arm64'
const env = { ...process.env, ANYOWL_FROM: resolve('dist'), ANYOWL_NO_BROWSER: '1' }
const run = (c, a, more) => execFileSync(c, a, { env, encoding: 'utf8', stdio: ['ignore', 'pipe', 'inherit'], timeout: 90_000, ...more })
const exe = win ? join(process.env.LOCALAPPDATA, 'Programs', 'anyowl', 'anyowl.exe') : join(homedir(), '.local', 'bin', 'anyowl')
const ps = line => run('powershell', ['-NoProfile', '-ExecutionPolicy', 'Bypass', '-Command', line]).trim()
const alive = () => (spawnSync(exe, ['status'], { env, encoding: 'utf8', timeout: 90_000 }).stdout ?? '').includes(' runs at ')
const until = async (what, f, seconds = 30) => {
  for (let i = 0; i < seconds * 4; i++) { if (await f()) return; await wait(250) }
  throw new Error('not within ' + seconds + ' seconds: ' + what)
}
let failed = false
const step = async (name, f) => {
  const began = Date.now()
  try {
    const note = await f()
    console.log(`ok   ${name} (${((Date.now() - began) / 1000).toFixed(1)} s)${note ? '\n     ' + String(note).trim().replaceAll('\n', '\n     ') : ''}`)
  } catch (e) {
    failed = true
    console.log(`NOT  ${name}: ${e.message}`)
  }
}
const install = () => win ? run('powershell', ['-NoProfile', '-ExecutionPolicy', 'Bypass', '-Command', "Get-Content -Raw install.ps1 | iex"]) : run('sh', ['-c', 'cat install.sh | sh'])
const path = () => ps("(Get-Item HKCU:\\Environment).GetValue('Path', '', 'DoNotExpandEnvironmentNames')")

run('bash', ['build.sh', '0.0.1-test'], { env: { ...env, TARGETS: `${os}/${arch}` }, timeout: 300_000 })
if (win) ps("Set-ItemProperty HKCU:\\Environment Path '%USERPROFILE%\\some tools;C:\\other' -Type ExpandString")

await step('refuses a download that was changed', () => {
  const sums = readFileSync('dist/SHA256SUMS', 'utf8')
  writeFileSync('dist/SHA256SUMS', sums.replace(/^\w{64}/gm, createHash('sha256').update('else').digest('hex')))
  let said = ''
  try { install() } catch (e) { said = 'refused' }
  writeFileSync('dist/SHA256SUMS', sums)
  if (!said || existsSync(exe)) throw new Error('it was installed')
})
await step('installs with one line', () => { const said = install(); if (!alive()) throw new Error('it does not run'); return said })
// The person's half, as the page does it.
const page = async () => {
  const [base, ticket] = run(exe, ['page']).split('\n')[0].split('/#ticket=')
  const ask = async (method, path, body, more) => {
    const r = await fetch(base + path, { method, headers: { 'Content-Type': 'application/json', Connection: 'close', ...more }, body: body && JSON.stringify(body) })
    if (!r.ok) throw new Error(`${path}: ${r.status} ${await r.text()}`)
    return r.status === 204 ? null : r.json()
  }
  const { key } = await ask('POST', '/ui/enter', { ticket })
  return (method, path, body, more = { 'X-Page-Key': key }) => ask(method, path, body, more)
}
await step('installs again over itself, while it runs, and keeps what the person chose', async () => {
  let ui = await page()
  const app = await ui('POST', '/ui/apps', { name: 'Notes' })
  await ui('PATCH', '/ui/ai/claude', { model: 'sonnet' })
  await ui('PATCH', '/ui/settings', { paused: true })
  install()
  if (!alive()) throw new Error('it does not run')
  ui = await page()
  const now = await ui('GET', '/ui/state?rev=-1')
  if (!now.settings.paused || now.ai.find(a => a.id === 'claude').model !== 'sonnet' || now.apps.length !== 1) throw new Error(JSON.stringify([now.settings, now.apps]))
  if (!(await ui('GET', '/v1/status', null, { Authorization: 'Bearer ' + app.token })).paused) throw new Error('the app is not told that it is paused')
  await ui('PATCH', '/ui/settings', { paused: false })
})
if (win) await step('the command is on the PATH, and nothing else there changed', () => {
  const now = path()
  if (!now.startsWith('%USERPROFILE%\\some tools;C:\\other;') || !now.endsWith('Programs\\anyowl') || now.split(';').length !== 3) throw new Error(now)
})
await step('starts the way the system starts it', async () => {
  run(exe, ['stop'])
  if (alive()) throw new Error('it did not stop')
  if (win) {
    const line = ps("(Get-Item HKCU:\\Software\\Microsoft\\Windows\\CurrentVersion\\Run).GetValue('anyowl')")
    if (!line.includes('anyowlw.exe')) throw new Error(line)
    ps(`Start-Process -FilePath ${line.split('" ')[0]}" -ArgumentList run`)
  } else if (mac) run('launchctl', ['kickstart', `gui/${process.getuid()}/dev.anyowl`])
  else run('systemctl', ['--user', 'start', 'default.target', 'anyowl'])
  await until('it runs', alive)
})
if (!win) await step('comes back after it was killed', async () => {
  const pid = () => run('sh', ['-c', 'pgrep -x anyowl || true']).trim()
  const was = pid()
  run('kill', ['-9', ...was.split('\n')])
  await until('it runs again', () => pid() && pid() !== was && alive(), 45)
})
if (existsSync('/usr/bin/xdg-open') || win || mac) await step('a website\'s button opens it, and it calls the site', async () => {
  let came = false
  const site = createServer((q, r) => r.end()).on('upgrade', (q, s) => { came = q.url === '/owl'; s.destroy() })
  await new Promise(go => site.listen(0, '127.0.0.1', go))
  const at = `anyowl://link?site=${encodeURIComponent(`http://127.0.0.1:${site.address().port}/owl`)}&code=ABCD123456`
  const open = { env: { ...process.env }, timeout: 30_000, encoding: 'utf8' }
  if (!win && !mac) {
    // A browser that asks nothing the first time it is opened.
    writeFileSync(join(homedir(), '.local/share/applications/test-browser.desktop'), '[Desktop Entry]\nType=Application\nName=Test\nExec=google-chrome --no-first-run --no-default-browser-check --user-data-dir=/tmp/test-browser %U\nMimeType=x-scheme-handler/http;\n')
    run('xdg-mime', ['default', 'test-browser.desktop', 'x-scheme-handler/http'])
  }
  const r = win ? spawnSync('powershell', ['-NoProfile', '-Command', `Start-Process '${at}'`], open) : mac ? spawnSync('open', [at], open) : spawnSync('sh', ['-c', `xvfb-run -a dbus-run-session -- sh -c 'xdg-open "${at}"; sleep 25' 2>&1`], open)
  try { await until('the site was called', () => came, 40) } catch (e) {
    const more = mac ? run('sh', ['-c', 'ps -axo command | grep -iE "safari|osascript|anyowl" | grep -v grep; ls ~/Applications']) : ''
    throw new Error(e.message + '\n' + (r.stdout || '') + (r.stderr || '') + more)
  } finally { site.close(); site.closeAllConnections() }
})
await step('is taken out, and leaves nothing that starts', async () => {
  const said = run(exe, ['uninstall', '--all'])
  await until('the program is gone', () => !existsSync(exe), 15)
  if (win) {
    if (existsSync(join(exe, '..'))) await until('its folder is gone', () => !existsSync(join(exe, '..')), 15)
    const left = ps("(Get-Item HKCU:\\Software\\Microsoft\\Windows\\CurrentVersion\\Run).GetValue('anyowl'); Test-Path HKCU:\\Software\\Classes\\anyowl; Get-Process anyowl* | Select-Object -Expand Path")
    if (left !== 'False') throw new Error(left)
    if (path() !== '%USERPROFILE%\\some tools;C:\\other') throw new Error(path())
  } else {
    const left = [mac && join(homedir(), 'Library/LaunchAgents/dev.anyowl.plist'), mac && join(homedir(), 'Applications/anyowl.app'), join(homedir(), '.config/systemd/user/anyowl.service'), join(homedir(), '.local/share/applications/anyowl.desktop')].filter(f => f && existsSync(f))
    if (left.length || run('sh', ['-c', 'pgrep -x anyowl || true']).trim()) throw new Error('left: ' + left)
  }
  return said
})
process.exit(failed ? 1 : 0)
