// Installs what build.sh makes, with the install line a person uses, on a computer that may be thrown away: it changes the account it
// runs in. node test/install.mjs
import { execFileSync, spawnSync } from 'node:child_process'
import { createHash } from 'node:crypto'
import { copyFileSync, existsSync, readFileSync, readdirSync, writeFileSync } from 'node:fs'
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
// What Windows starts by itself, and what runs now, has to be the program without a console: another one opens a black window.
const runKey = 'HKCU:\\Software\\Microsoft\\Windows\\CurrentVersion\\Run', linkKey = 'HKCU:\\Software\\Classes\\anyowl\\shell\\open\\command'
const uninstall = 'HKCU:\\Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall\\AnyOwl'
const noWindow = () => {
  const lines = ps(`(Get-Item ${runKey}).GetValue('anyowl'); (Get-Item ${linkKey}).GetValue(''); $e = Get-ItemProperty ${uninstall}; $e.UninstallString; $e.QuietUninstallString; Get-Process anyowl* | ForEach-Object { '"' + $_.Path + '"' }`).split(/\r?\n/)
  if (lines.length < 5) throw new Error('something is missing: ' + lines)
  for (const line of lines) {
    const file = line.split('"')[1], b = readFileSync(file)
    if (b.readUInt16LE(b.readUInt32LE(0x3c) + 24 + 68) !== 2) throw new Error('this opens a black window: ' + line)
  }
}
const install = () => win ? run('powershell', ['-NoProfile', '-ExecutionPolicy', 'Bypass', '-Command', "Get-Content -Raw install.ps1 | iex"]) : run('sh', ['-c', 'cat install.sh | sh'])
const path = () => ps("(Get-Item HKCU:\\Environment).GetValue('Path', '', 'DoNotExpandEnvironmentNames')")

// MADE is the version of files that are in dist/ already.
const version = process.env.MADE || '0.0.1-test'
if (!process.env.MADE) run('bash', ['pack/build.sh', version], { env: { ...env, TARGETS: `${os}/${arch}` }, timeout: 300_000 })
if (win) ps("Set-ItemProperty HKCU:\\Environment Path '%USERPROFILE%\\some tools;C:\\other' -Type ExpandString")

await step('refuses a download that was changed', () => {
  const sums = readFileSync('dist/SHA256SUMS', 'utf8')
  writeFileSync('dist/SHA256SUMS', sums.replace(/^\w{64}/gm, createHash('sha256').update('else').digest('hex')))
  let said = ''
  try { install() } catch (e) { said = 'refused' }
  writeFileSync('dist/SHA256SUMS', sums)
  if (!said || existsSync(exe)) throw new Error('it was installed')
})
await step('installs with one line', () => { const said = install(); if (!alive()) throw new Error('it does not run'); if (win) noWindow(); return said })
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
    const more = mac ? run('sh', ['-c', 'ps -axo command | grep -iE "safari|osascript|anyowl" | grep -v grep; ls ~/Applications /Applications']) : ''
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
    const left = [mac && join(homedir(), 'Library/LaunchAgents/dev.anyowl.plist'), mac && '/Applications/AnyOwl.app', join(homedir(), 'Applications/AnyOwl.app'), join(homedir(), '.config/systemd/user/anyowl.service'), join(homedir(), '.local/share/applications/anyowl.desktop')].filter(f => f && existsSync(f))
    if (left.length) throw new Error('left: ' + left)
    await until('nothing of it runs', () => !run('sh', ['-c', 'pgrep -x anyowl || true']).trim(), 15)
  }
  return said
})
// The same for somebody who never sees a terminal: a file that is opened, and the lists where the system shows its programs.
const menu = win && join(process.env.APPDATA, 'Microsoft\\Windows\\Start Menu\\Programs\\AnyOwl.url')
const app = '/Applications/AnyOwl.app', setup = arch === 'amd64' ? 'dist/AnyOwl-Setup.exe' : 'dist/AnyOwl-Setup-arm64.exe'
if (win || mac) {
  if (mac && !process.env.MADE) run('sh', ['pack/mac/make.sh', version])
  const opened = async () => {
    if (win) {
      copyFileSync(setup, join(process.env.TEMP, 'AnyOwl-Setup (1).exe')) // As a browser calls the second one.
      const r = spawnSync(join(process.env.TEMP, 'AnyOwl-Setup (1).exe'), [], { env, timeout: 60_000 })
      if (r.status !== 0) throw new Error(`it ended with ${r.status} ${r.error ?? ''}`)
    } else {
      run('sh', ['-c', 'rm -rf /tmp/got && mkdir /tmp/got && ditto -x -k dist/AnyOwl-Mac.zip /tmp/got && codesign --verify --strict "/tmp/got/Install AnyOwl.app" && open -W --env ANYOWL_NO_BROWSER=1 "/tmp/got/Install AnyOwl.app"'])
    }
    await until('it runs', alive)
  }
  // What a Mac asks itself about a file that a browser brought. Who signed it stays out of the log.
  if (mac && process.env.SIGNED === 'true') await step('a Mac opens the downloaded file without a warning', async () => {
    run('sh', ['-c', `rm -rf /tmp/gate && mkdir /tmp/gate && ditto -x -k dist/AnyOwl-Mac.zip /tmp/gate && tar -xzf dist/anyowl-darwin-${arch}.tar.gz -C /tmp/gate anyowl`])
    const it = '/tmp/gate/Install AnyOwl.app'
    for (const f of [it, it + '/Contents/Helpers/anyowl', '/tmp/gate/anyowl']) run('codesign', ['--verify', '--strict', '--check-notarization', '-R=notarized', f])
    run('xcrun', ['stapler', 'validate', it])
    run('sh', ['-c', 'xattr -rw com.apple.quarantine "0081;$(printf %x $(date +%s));Safari;" "/tmp/gate/Install AnyOwl.app"']) // As a browser marks it.
    const gate = spawnSync('spctl', ['--assess', '--type', 'execute', '--verbose=2', it], { encoding: 'utf8' })
    if (gate.status !== 0 || !gate.stderr.includes('source=Notarized Developer ID')) throw new Error(gate.stderr.replace(/^origin=.*$/m, ''))
    return 'accepted, source=Notarized Developer ID'
  })
  await step('is installed by opening the file', async () => {
    await opened()
    if (win) {
      const seen = ps(`$e = Get-ItemProperty ${uninstall}; $v = (Get-Item '${exe}').VersionInfo; Add-Type -AssemblyName System.Drawing; $i = [Drawing.Icon]::ExtractAssociatedIcon('${exe}').ToBitmap().GetPixel(16, 26).Name; "$($e.DisplayName) $($e.DisplayVersion)|$($v.ProductName) $($v.ProductVersion)|$i"`)
      if (!seen.startsWith(`AnyOwl ${version}|AnyOwl ${version}|ff`) || !existsSync(menu)) throw new Error(seen + existsSync(menu))
      noWindow()
      return seen
    }
    if (!existsSync(app)) throw new Error('it is not among the applications')
  })
  await step('is opened again, and replaces the one that runs', async () => {
    if (win) {
      // As an earlier version left it: the program with a console, everywhere.
      run(exe, ['stop'])
      ps(`Set-ItemProperty ${runKey} anyowl '"${exe}" run'; Set-Item ${linkKey} '"${exe}" link "%1"'; Start-Process -WindowStyle Hidden '${exe}' -ArgumentList run`)
      await until('the earlier one runs', alive)
    }
    await opened()
    if (win) noWindow()
  })
  if (win) await step('starts at sign-in, and by its line in the Start menu, with no window', async () => {
    const windows = () => ps("(Get-CimInstance Win32_Process -Filter \"Name like 'anyowl%'\" | ForEach-Object { $p = $_.ProcessId; Get-CimInstance Win32_Process -Filter \"ParentProcessId=$p and Name='conhost.exe'\" } | Measure-Object).Count")
    run(exe, ['stop'])
    const line = ps(`(Get-Item ${runKey}).GetValue('anyowl')`)
    ps(`(New-Object -ComObject WScript.Shell).Run('${line}')`)
    await until('it runs', alive)
    if (windows() !== '0') throw new Error('it has a console')
    ps(`Start-Process '${menu}'`)
    if (windows() !== '0') throw new Error('opening it made a console')
  })
  if (win) await step('is installed without a word, as WinGet does it', async () => {
    const r = spawnSync(setup, ['--quiet'], { env, timeout: 60_000 })
    if (r.status !== 0) throw new Error(`it ended with ${r.status} ${r.error ?? ''}`)
    await until('it runs', alive)
  })
  await step('is removed the way the system does it, and keeps what the person chose', async () => {
    if (win) ps(`Start-Process -Wait -FilePath cmd -ArgumentList ('/c ' + (Get-ItemProperty ${uninstall}).QuietUninstallString)`)
    else run('mv', [app, join(homedir(), '.Trash/AnyOwl.app')])
    await until('the program is gone', () => !existsSync(exe) && !alive(), 100)
    if (win && (existsSync(menu) || ps(`Test-Path ${uninstall}`) !== 'False')) throw new Error('it is still in a list')
    if (mac && existsSync(join(homedir(), 'Library/LaunchAgents/dev.anyowl.plist'))) throw new Error('it would start again')
    if (!existsSync(join(homedir(), '.anyowl', 'state.json'))) throw new Error('nothing is left of it: ' + readdirSync(join(homedir(), '.anyowl')))
  })
  await step('is installed once more', opened)
} else await step('is installed once more', () => { install(); if (!alive()) throw new Error('it does not run') })
await step('is removed on its page, with all it remembers', async () => {
  const ui = await page()
  await ui('POST', '/ui/leave', { all: true })
  await until('the program is gone', () => !existsSync(exe), 20)
  if (win) await until('its folder is gone', () => !existsSync(join(exe, '..')), 15)
  await until('what it remembered is gone', () => !existsSync(join(homedir(), '.anyowl')), 10)
  const runs = win ? ps('Get-Process anyowl* | Select-Object -Expand Path') : run('sh', ['-c', 'pgrep -x anyowl || true']).trim()
  if (runs || mac && existsSync(app)) throw new Error('left: ' + runs)
})
if (!process.env.MADE) await step('is built and installed as INSTALL.md says', async () => {
  const lines = new RegExp('```' + (win ? 'powershell' : 'sh') + '\\n([^`]*go build[^`]*)```').exec(readFileSync('INSTALL.md', 'utf8'))[1].trim().split(/\r?\n/).slice(2)
  if (win) ps(lines.join('; '))
  else run('sh', ['-ec', lines.join('\n')])
  const here = win ? exe : resolve('anyowl'), runs = () => existsSync(here) && (spawnSync(here, ['status'], { env, encoding: 'utf8', timeout: 90_000 }).stdout ?? '').includes(' runs at ')
  await until('it runs', runs)
  if (win) noWindow()
  run(here, ['uninstall', '--all'])
  await until('it is gone', () => win ? !existsSync(here) : !runs(), 15) // What was built in another folder stays there.
})
process.exit(failed ? 1 : 0)
