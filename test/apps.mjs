// Installs an app from a real repository on GitHub, as the person does it on the page, opens it, and takes it away again.
//   node test/apps.mjs [address], on a computer that may be thrown away
import { execFileSync } from 'node:child_process'
import { existsSync, mkdtempSync, readdirSync, readFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { setTimeout as wait } from 'node:timers/promises'
import assert from 'node:assert/strict'

const address = process.argv[2] ?? 'https://github.com/limulidae/anyowl-sample-apps', temp = mkdtempSync(join(tmpdir(), 'apps-')), home = join(temp, 'home'), exe = join(temp, 'anyowl.exe')
Object.assign(process.env, { ANYOWL_HOME: home, ANYOWL_NO_BROWSER: '1' })
execFileSync('go', ['build', '-o', exe, '.'], { stdio: 'inherit' })
execFileSync(exe, ['start'], { stdio: 'inherit' })
const ok = words => console.log('ok   ' + words)
try {
  const at = 'http://127.0.0.1:' + JSON.parse(readFileSync(join(home, 'daemon.json'))).port
  const ticket = /ticket=([^&\s]+)/.exec(execFileSync(exe, ['page'], { encoding: 'utf8' }))[1]
  const { key } = await (await fetch(at + '/ui/enter', { method: 'POST', body: JSON.stringify({ ticket }) })).json()
  const page = async (method, path, body) => {
    const r = await fetch(at + path, { method, headers: { 'X-Page-Key': key }, body: body && JSON.stringify(body) })
    const v = r.status === 204 ? {} : await r.json()
    if (!r.ok) throw new Error(`${path}: ${JSON.stringify(v)}`)
    return v
  }
  const until = async (what, f, seconds = 120) => {
    for (const end = Date.now() + seconds * 1000; Date.now() < end; await wait(300)) { const v = await f(await page('GET', '/ui/state?rev=-1')); if (v) return v }
    throw new Error('it took too long: ' + what)
  }
  await assert.rejects(page('POST', '/ui/install/look', { address: 'https://github.com/limulidae/AnyOwl' }), /install_list/)
  const list = await page('POST', '/ui/install/look', { address }), app = list.apps.find(a => a.file)
  console.log(JSON.stringify(list))
  ok(`${list.repo} ${list.tag} offers ${list.apps.map(a => a.name).join(', ')}`)
  await page('POST', '/ui/install', { repo: list.repo, tag: list.tag, names: [app.name] })
  const over = await until('it is installed', s => s.installing?.over && s.installing)
  assert.equal(over.apps[0].code, undefined, JSON.stringify(over))
  const [here] = (await page('GET', '/ui/state?rev=-1')).installed, folder = join(home, 'apps', here.id)
  assert.deepEqual([here.name, here.repo, here.tag], [app.name, list.repo, list.tag])
  ok(`${here.name} is installed: ${readdirSync(folder).join(', ')}`)
  if (process.platform === 'win32') {
    assert.match(readFileSync(join(folder, here.open) + ':Zone.Identifier', 'utf8'), /ZoneId=3/)
    ok('Windows knows that it came from the internet, and looks at it before it runs')
  }
  if (process.platform === 'darwin') {
    execFileSync('/usr/bin/xattr', ['-p', 'com.apple.quarantine', join(folder, here.open)], { stdio: 'inherit' })
    ok('the Mac knows that it came from the internet, and looks at it before it runs')
  }
  if (process.platform === 'linux') {
    await page('POST', `/ui/installed/${here.id}/open`)
    const link = await until('it asks for permission', s => s.links[0], 30)
    assert.equal(link.app, here.name)
    ok('it opens, and asks for permission as every app does')
    execFileSync('pkill', ['-f', folder])
    await wait(500)
  }
  await page('DELETE', '/ui/installed/' + here.id)
  assert.ok(!existsSync(folder))
  assert.deepEqual(readdirSync(join(home, 'apps')), [])
  ok('it is taken away, and nothing of it is left')
} finally {
  execFileSync(exe, ['stop'], { stdio: 'inherit' })
}
process.exit(0)
