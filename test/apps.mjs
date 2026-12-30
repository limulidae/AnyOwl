// Installs the apps of a real repository on GitHub, as the person does it on the page: installs one, opens it, lets it ask, closes it, opens it
// again on the page and, after AnyOwl was started anew, from where the system lists programs, and takes it away.
// It uses the AnyOwl folder of whoever runs it, so only on a computer that is thrown away: CI=1 node test/apps.mjs [address]
import { execFileSync, spawn } from 'node:child_process'
import { existsSync, mkdirSync, mkdtempSync, readdirSync, readFileSync, writeFileSync } from 'node:fs'
import { homedir, tmpdir } from 'node:os'
import { join } from 'node:path'
import { setTimeout as wait } from 'node:timers/promises'
import assert from 'node:assert/strict'

assert.ok(process.env.CI, 'only on a computer that is thrown away')
const address = process.argv[2] ?? 'https://github.com/limulidae/anyowl-sample-apps', system = { win32: 'windows', darwin: 'mac' }[process.platform] ?? 'linux'
const temp = mkdtempSync(join(tmpdir(), 'apps-')), home = join(homedir(), '.anyowl'), exe = join(temp, 'anyowl.exe'), standin = join(temp, 'standin.exe')
const settings = { windows: process.env.APPDATA, mac: join(homedir(), 'Library', 'Application Support'), linux: process.env.XDG_CONFIG_HOME ?? join(homedir(), '.config') }[system]
process.env.ANYOWL_NO_BROWSER = '1'
execFileSync('go', ['build', '-o', exe, '.'], { stdio: 'inherit' })
execFileSync('go', ['build', '-o', standin, './test/standin'], { stdio: 'inherit' })
const ai = spawn(standin, ['127.0.0.1:9321'], { stdio: 'ignore', env: { ...process.env, MODELS: 'gemma' } })
mkdirSync(home, { recursive: true })
writeFileSync(join(home, 'state.json'), JSON.stringify({ ais: { ollama: { address: 'http://127.0.0.1:9321/v1' } }, apps: [], paths: [] }))
execFileSync(exe, ['start'], { stdio: 'inherit' })
const ok = words => console.log('ok   ' + words)
const ps = line => execFileSync('pwsh', ['-NoProfile', '-Command', line], { encoding: 'utf8', maxBuffer: 1e8 }).trim()
// picture writes what is on the screen into the log.
function picture(name) {
  try {
    const file = join(temp, name + '.png')
    if (system === 'windows') ps(`Add-Type -AssemblyName System.Drawing, System.Windows.Forms; $b = [Windows.Forms.SystemInformation]::VirtualScreen; $i = New-Object Drawing.Bitmap $b.Width, $b.Height; [Drawing.Graphics]::FromImage($i).CopyFromScreen($b.Location, [Drawing.Point]::Empty, $b.Size); $i.Save('${file}', 'png')`)
    else if (system === 'mac') execFileSync('screencapture', ['-x', file])
    else return
    for (const part of readFileSync(file).toString('base64').match(/.{1,60000}/g)) console.log(`PICTURE ${name}-${system}.png ${part}`)
  } catch (e) { console.log('     no picture: ' + e.message.slice(0, 200)) }
}
let failed = false
setTimeout(() => { console.log('NOT  it takes too long'); picture('stuck'); process.exit(1) }, 600_000).unref()
try {
  let at, key
  const enter = async () => {
    at = 'http://127.0.0.1:' + JSON.parse(readFileSync(join(home, 'daemon.json'))).port
    const ticket = /ticket=([^&\s]+)/.exec(execFileSync(exe, ['page'], { encoding: 'utf8' }))[1]
    key = (await (await fetch(at + '/ui/enter', { method: 'POST', body: JSON.stringify({ ticket }) })).json()).key
  }
  await enter()
  const page = async (method, path, body) => {
    const r = await fetch(at + path, { method, headers: { 'X-Page-Key': key }, body: body && JSON.stringify(body) }), v = r.status === 204 ? {} : await r.json()
    if (!r.ok) throw new Error(`${path}: ${JSON.stringify(v)}`)
    return v
  }
  const state = () => page('GET', '/ui/state?rev=-1')
  const until = async (what, f, seconds = 60) => {
    for (const end = Date.now() + seconds * 1000; Date.now() < end; await wait(300)) { const v = await f(); if (v) return v }
    throw new Error('it took too long: ' + what)
  }
  await assert.rejects(page('POST', '/ui/install/look', { address: 'https://github.com/limulidae/AnyOwl' }), /install_list/)
  const list = await page('POST', '/ui/install/look', { address })
  ok(`${list.repo} ${list.tag} offers ${list.apps.map(a => `${a.name} (${a.file})`).join(', ')}`)
  const names = list.apps.filter(a => a.file).map(a => a.name)
  await page('POST', '/ui/install', { repo: list.repo, tag: list.tag, names })
  const over = await until('they are installed', async () => { const s = await state(); return s.installing?.over && s.installing }, 120)
  assert.deepEqual(over.apps.filter(a => a.code), [], JSON.stringify(over))
  for (const here of (await state()).installed) {
    const folder = join(home, 'apps', here.id), file = system === 'mac' ? here.menu : join(folder, here.open), says = async () => (await state()).installed.find(a => a.id === here.id).runs
    assert.ok(here.menu && existsSync(here.menu), 'the person does not find it among their programs: ' + here.menu)
    ok(`${here.name} is among the person's programs: ${here.menu}`)
    assert.equal(await says(), false)
    assert.deepEqual([names.includes(here.name), here.repo, here.tag], [true, list.repo, list.tag])
    ok(`${here.name} is installed: ${readdirSync(folder).join(', ')}`)
    const running = join(settings, here.name, 'running.json'), runs = () => existsSync(running), open = () => page('POST', `/ui/installed/${here.id}/open`)
    if (system !== 'linux') {
      if (system === 'windows') assert.match(readFileSync(file + ':Zone.Identifier', 'utf8'), /ZoneId=3/)
      else execFileSync('/usr/bin/xattr', ['-p', 'com.apple.quarantine', file], { stdio: 'inherit' })
      const opening = open().catch(e => console.log('     ' + e.message))
      await wait(8000)
      if (system === 'windows') console.log(ps('Get-Process | Where-Object MainWindowTitle | Format-Table Name, MainWindowTitle | Out-String; (Get-Process smartscreen -ErrorAction SilentlyContinue).Count; exit 0'))
      picture(here.id + '-1-opened')
      ok(`the system knows that ${here.name} came from the internet, and ${runs() ? 'opens it' : 'asks the person first'}`)
      if (!runs()) {
        // Nobody can press on the system's own window here. This is what it does when the person allows the app.
        if (system === 'windows') ps(`Get-Process smartscreen -ErrorAction SilentlyContinue | Stop-Process -Force; Unblock-File '${file}'`)
        else {
          execFileSync('/usr/bin/xattr', ['-dr', 'com.apple.quarantine', file])
          execFileSync('sh', ['-c', 'pkill -9 -f AppTranslocation; pkill -x open; killall CoreServicesUIAgent; sleep 2'])
        }
        await Promise.race([opening, wait(15_000).then(() => console.log('     the first opening does not come to an end'))])
      }
    }
    if (!runs()) await open().catch(e => {
      if (system === 'mac') try { console.log(execFileSync('sh', ['-c', `ls -la '${file}'/Contents '${file}'/Contents/MacOS; codesign -dvv '${file}' 2>&1; spctl -a -vv '${file}' 2>&1; xattr -lr '${file}'; ps ax | grep -i 'small-talk\\|Small talk' | head`], { encoding: 'utf8' })) } catch (e) { console.log(e.message) }
      throw e
    })
    // From here on the app's own page is played: it asks for permission, gets it, and asks its question.
    let app, Cookie, leave
    const look = async () => {
      app = await until(here.name + ' runs', () => { try { return JSON.parse(readFileSync(running)) } catch { return null } }, 40)
      const its = await (await fetch(app.At + '/ticket', { method: 'POST', headers: { Authorization: app.Key } })).text()
      Cookie = (await fetch(`${app.At}/?ticket=${its}`)).headers.get('set-cookie').split(';')[0]
      leave = new AbortController()
      fetch(app.At + '/state', { headers: { Cookie }, signal: leave.signal }).catch(() => {})
    }
    const shut = async () => {
      leave.abort()
      if (system === 'windows') ps('Get-Process msedge, chrome, firefox -ErrorAction SilentlyContinue | Stop-Process -Force; exit 0')
      else if (system === 'mac') execFileSync('sh', ['-c', 'pkill -x Safari || true'])
      await until(here.name + ' ends with its page', () => !runs(), 90)
    }
    await look()
    await until('AnyOwl sees that it is open', says, 10)
    await wait(3000)
    picture(here.id + '-2-runs')
    await fetch(app.At + '/connect', { method: 'POST', headers: { Cookie } })
    const link = await until('it asks for permission', async () => (await state()).links[0], 30)
    assert.equal(link.app, here.name)
    await page('POST', '/ui/links/' + link.id, { yes: true, rights: {} })
    const one = await until('it is connected', async () => (await state()).apps.find(a => a.name === here.name), 30)
    await wait(1500)
    const said = await (await fetch(app.At + '/ask', { method: 'POST', headers: { Cookie }, body: JSON.stringify({ text: 'Which bird? <<say An owl.>>' }) })).text()
    assert.match(said, /owl/i, said)
    ok(`${here.name} opens, asks for permission as every app does, and gets an answer`)
    const first = app.Key
    await open()
    await wait(4000)
    assert.equal(JSON.parse(readFileSync(running)).Key, first, 'it was started a second time')
    await shut()
    await until('AnyOwl sees that it is closed', async () => !await says(), 20)
    ok(`${here.name} opened twice is one, and AnyOwl says that it is closed when it is`)
    await open()
    await look()
    await until('AnyOwl sees that it is open again', says, 10)
    await shut()
    // The computer was started anew: nothing runs but AnyOwl. The person takes the app from where the system lists programs.
    execFileSync(exe, ['stop'], { stdio: 'inherit' })
    execFileSync(exe, ['start'], { stdio: 'inherit' })
    await enter()
    if (system === 'windows') spawn('explorer.exe', [here.menu], { detached: true, stdio: 'ignore' }).unref()
    else if (system === 'mac') execFileSync('/usr/bin/open', [here.menu])
    else {
      try { console.log(execFileSync('desktop-file-validate', [here.menu], { encoding: 'utf8' })) } catch (e) { if (e.code !== 'ENOENT') throw e }
      spawn('sh', ['-c', /^Exec=(.*)$/m.exec(readFileSync(here.menu, 'utf8'))[1]], { detached: true, stdio: 'ignore' }).unref()
    }
    await look()
    await until('AnyOwl sees that it is open', says, 10)
    await until('it may still ask', async () => /owl/i.test(await (await fetch(app.At + '/ask', { method: 'POST', headers: { Cookie }, body: JSON.stringify({ text: 'Which bird? <<say An owl.>>' }) })).text()), 20)
    ok(`${here.name} opens again on the page, and after a new start from ${here.menu}, without asking for permission once more`)
    // The first is taken away while it runs. Windows does not allow that, and the page says to close it.
    let gone = false
    if (here.name === names[0]) {
      const no = await page('DELETE', '/ui/installed/' + here.id).then(() => { gone = true }, e => e.message)
      if (!gone) { assert.match(no, /install_open/); assert.ok(existsSync(file)); ok(`${here.name} is open, so it cannot be taken away yet`) }
    }
    await shut()
    if (!gone) await page('DELETE', '/ui/installed/' + here.id)
    assert.ok(!existsSync(folder), 'its folder is still there')
    assert.ok(!existsSync(here.menu), 'it is still among the programs')
    assert.ok(!(await state()).apps.some(a => a.id === one.id), 'it is still connected')
    ok(`${here.name} is taken away: its folder and its connection are gone`)
  }
  await until('nothing is left in the folder', () => !readdirSync(join(home, 'apps')).length)
  assert.deepEqual((await state()).installed, [])
  ok('nothing is left')
} catch (e) {
  failed = true
  console.log('NOT  ' + e.stack)
  picture('failed')
} finally {
  execFileSync(exe, ['stop'], { stdio: 'inherit' })
  ai.kill()
}
process.exit(failed ? 1 : 0)
