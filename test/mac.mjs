// The ways to install AnyOwl on a Mac, one over the other: the file that is opened, Homebrew, and the one line in a terminal. And several
// people on one Mac. On a Mac that may be thrown away: node test/mac.mjs
import { execFileSync, spawnSync } from 'node:child_process'
import { cpSync, existsSync, mkdirSync, readFileSync, readdirSync, rmSync, writeFileSync } from 'node:fs'
import { homedir } from 'node:os'
import { join, resolve } from 'node:path'
import { setTimeout as wait } from 'node:timers/promises'

if (!process.env.CI || process.platform !== 'darwin') throw new Error('this is for a Mac that may be thrown away')
const env = { ...process.env, ANYOWL_NO_BROWSER: '1', ANYOWL_NO_SAMPLES: '1', HOMEBREW_NO_AUTO_UPDATE: '1', HOMEBREW_NO_ENV_HINTS: '1', HOMEBREW_NO_INSTALL_CLEANUP: '1' }
const run = (c, a, more) => execFileSync(c, a, { env, encoding: 'utf8', stdio: ['ignore', 'pipe', 'pipe'], timeout: 180_000, ...more })
const sh = (line, more) => run('sh', ['-c', line], more).trim()
const home = homedir(), exe = join(home, '.local/bin/anyowl'), app = '/Applications/AnyOwl.app', plist = join(home, 'Library/LaunchAgents/dev.anyowl.plist')
const said = (...a) => spawnSync(exe, a, { env, encoding: 'utf8', timeout: 60_000 }).stdout?.trim() ?? ''
const until = async (what, f, seconds = 30) => {
  for (let i = 0; i < seconds * 4; i++) { if (await f()) return; await wait(250) }
  throw new Error(`not within ${seconds} seconds: ${what}`)
}
const same = (what, is, want) => { if (JSON.stringify(is) !== JSON.stringify(want)) throw new Error(`${what}: ${JSON.stringify(is)}, and not ${JSON.stringify(want)}`) }
let failed = false
const step = async (name, f) => {
  const began = Date.now()
  try {
    await f()
    console.log(`ok   ${name} (${((Date.now() - began) / 1000).toFixed(1)} s)`)
  } catch (e) {
    failed = true
    console.log(`NOT  ${name}: ${e.message}\n${e.stdout ?? ''}${e.stderr ?? ''}`)
  }
}

// Two versions, with one after the other, as Homebrew and a person would get them.
const older = '0.0.1', newer = '0.0.2', tap = 'anyowl/ways'
for (const version of [older, newer]) {
  sh(`sh pack/build.sh ${version} && REHEARSE=1 sh pack/mac/make.sh ${version}`, { env: { ...env, TARGETS: 'darwin/amd64 darwin/arm64' } })
  rmSync('ways/' + version, { recursive: true, force: true })
  cpSync('dist', 'ways/' + version, { recursive: true })
  sh(`ditto -x -k ways/${version}/AnyOwl-Mac.zip ways/${version}/open`)
  sh(`xattr -r -w com.apple.quarantine "0081;0;Safari;" "ways/${version}/open/Install AnyOwl.app/Contents/Helpers/AnyOwl.app"`) // As a browser marks it.
}
run('brew', ['tap-new', '--no-git', tap])
const cask = join(run('brew', ['--repository', tap]).trim(), 'Casks/anyowl.rb')
mkdirSync(join(cask, '..'), { recursive: true })
spawnSync('brew', ['trust', tap])
const offer = version => writeFileSync(cask, sh(`sh pack/mac/homebrew/make.sh ${version} ways/${version}/AnyOwl-Mac.zip`).replace(/url ".*"/, `url "file://${resolve('ways', version, 'AnyOwl-Mac.zip')}"`) + '\n')

const open = version => sh(`open -W --env ANYOWL_NO_BROWSER=1 --env ANYOWL_NO_SAMPLES=1 "ways/${version}/open/Install AnyOwl.app" 2>&1 || true`) // "open" complains when it is over before it began to wait.
const line = version => sh('cat install.sh | sh', { env: { ...env, ANYOWL_FROM: resolve('ways', version) } })
const brew = (...a) => run('brew', a)
const all = () => sh(`pgrep -u ${process.getuid()} -x anyowl || true`).split('\n').filter(Boolean)
const mine = () => sh(`pgrep -u ${process.getuid()} -f 'bin/anyowl run$' || true`).split('\n').filter(Boolean) // Without the owl in the menu bar.
// However it came: one program, one that runs, one application, one thing that starts at sign-in.
const one = async version => {
  await until('it runs', () => said('status').includes(' runs at '))
  same('the version', said('version'), 'anyowl ' + version)
  if (!said('status').includes(`AnyOwl ${version} runs at http://127.0.0.1:7717`)) throw new Error('another one runs: ' + said('status'))
  same('how many run', mine().length, 1)
  same('programs', readdirSync(join(home, '.local/bin')).filter(f => /anyowl/i.test(f)), ['anyowl'])
  same('applications', ['/Applications', join(home, 'Applications')].flatMap(d => existsSync(d) ? readdirSync(d).filter(f => /anyowl/i.test(f)).map(f => join(d, f)) : []), [app])
  const signed = spawnSync('codesign', ['-dv', app], { encoding: 'utf8' }).stderr
  if (!signed.includes('Identifier=dev.anyowl') || signed.includes('adhoc')) throw new Error('the application is not the one that came along: ' + signed)
  run('codesign', ['--verify', '--strict', '--deep', app])
  if (sh(`xattr -r ${app}`).includes('quarantine')) throw new Error('the Mac would ask about the application again')
  same('what starts at sign-in', readdirSync(join(home, 'Library/LaunchAgents')).filter(f => /anyowl/i.test(f)), ['dev.anyowl.plist'])
}
const none = async () => {
  await until('nothing of it runs', () => !all().length, 15)
  same('what is left', [exe, app, plist].filter(existsSync), [])
}
const page = async () => {
  const [base, ticket] = said('page').split('\n')[0].split('/#ticket=')
  const ask = async (method, path, body, more) => {
    const r = await fetch(base + path, { method, headers: { 'Content-Type': 'application/json', Connection: 'close', ...more }, body: body && JSON.stringify(body) })
    if (!r.ok) throw new Error(`${path}: ${r.status} ${await r.text()}`)
    return r.status === 204 ? null : r.json()
  }
  const { key } = await ask('POST', '/ui/enter', { ticket })
  return (method, path, body) => ask(method, path, body, { 'X-Page-Key': key })
}
const kept = async () => same('the apps', (await (await page())('GET', '/ui/state?rev=-1')).apps.map(a => a.name), ['Notes'])

await step('the file for Homebrew is written as Homebrew wants it', () => { offer(newer); brew('style', cask) })
await step('the file, then Homebrew with a newer one, then the one line: there is one AnyOwl, and it keeps what the person chose', async () => {
  open(older); await one(older)
  await (await page())('POST', '/ui/apps', { name: 'Notes' })
  offer(newer); brew('install', '--cask', tap + '/anyowl'); await one(newer); await kept()
  line(newer); await one(newer); await kept()
})
await step('Homebrew has put the command where a new terminal finds it', () => same('the version', run('zsh', ['-lic', 'anyowl version']).trim().split('\n').at(-1), 'anyowl ' + newer))
await step('an old download that is opened again does not take the place of a newer one', async () => { open(older); await one(newer); await kept() })
await step('Homebrew takes out what the one line put over it', async () => { brew('uninstall', '--cask', 'anyowl'); await none() })
await step('Homebrew brings a newer version, and the settings stay', async () => {
  offer(older); brew('install', '--cask', tap + '/anyowl'); await one(older); await kept()
  offer(newer); brew('upgrade', '--cask', tap + '/anyowl'); await one(newer); await kept()
})
await step('after it was removed on its page, Homebrew does not think that it is still there', async () => {
  await (await page())('POST', '/ui/leave', { all: false }); await none()
  await until('Homebrew has forgotten it', () => !brew('list', '--cask').includes('anyowl'), 60)
  brew('install', '--cask', tap + '/anyowl'); await one(newer); await kept()
})
await step('after it was removed in a terminal, that says what to do about Homebrew', async () => {
  if (!said('uninstall').includes('brew uninstall anyowl')) throw new Error('it does not say it')
  await none()
  if (/still has it/.test(brew('uninstall', '--cask', 'anyowl'))) throw new Error('and Homebrew says it too')
  await none()
})
await step('the application may be moved into a folder', async () => {
  open(older); await one(older)
  mkdirSync('/Applications/Mine', { recursive: true }); sh(`mv ${app} /Applications/Mine/`)
  await wait(80_000)
  if (!said('status').includes(' runs at ')) throw new Error('it removed itself')
  open(newer)
  await until('the newer one runs', () => said('status').includes(`AnyOwl ${newer} runs at `))
  same('applications', [app, '/Applications/Mine/AnyOwl.app'].filter(existsSync), ['/Applications/Mine/AnyOwl.app'])
  said('uninstall'); await none()
  same('what is left in the folder', readdirSync('/Applications/Mine'), [])
})
await step('the one line, then the file, then the Bin', async () => {
  line(older); await one(older)
  open(newer); await one(newer); await kept()
  sh(`mv ${app} ~/.Trash/`)
  await until('the program is gone', () => !existsSync(exe), 100)
  await none()
})
await step('with sudo it installs nothing, and says why', () => {
  const r = spawnSync('sh', ['-c', 'cat install.sh | sudo -E sh'], { env: { ...env, ANYOWL_FROM: resolve('ways', newer) }, encoding: 'utf8' })
  if (!r.status || !r.stderr.includes('without sudo')) throw new Error(r.stdout + r.stderr)
  same('what is there', [exe, app, plist].filter(existsSync), [])
})

// Two more people. Nobody is signed in on a screen as one of them, so theirs is started without the list of what starts at sign-in.
const secret = 'Pa55-' + Math.random().toString(36).slice(2)
const as = (who, line) => sh(`sudo -u ${who} -H env -u TMPDIR ANYOWL_NO_BROWSER=1 ANYOWL_NO_SAMPLES=1 ANYOWL_FROM=/tmp/ways sh -c '${line}'`, { cwd: '/' })
const has = who => as(who, 'cd; ls -d ~/Applications/AnyOwl.app ~/.local/bin/anyowl 2>/dev/null; ~/.local/bin/anyowl status 2>/dev/null | grep -c " runs at " || true')
sh(`rm -rf /tmp/ways && cp -R ways/${newer} /tmp/ways && cp install.sh /tmp/ways/ && chmod -R a+rX /tmp/ways`)
sh(`sudo sysadminctl -addUser sam -password ${secret} -fullName Sam && sudo sysadminctl -addUser kim -admin -password ${secret} -fullName Kim`)
for (const [who, what] of [['sam', 'without administrator rights'], ['kim', 'who is an administrator too']]) {
  await step(`another person, ${what}, has an AnyOwl of their own, and it goes without a trace of the first one's`, async () => {
    if (!existsSync(exe)) { open(newer); await one(newer) }
    const was = mine()
    as(who, 'cd; sh /tmp/ways/install.sh')
    same('what they have', has(who).split('\n').sort(), [`/Users/${who}/.local/bin/anyowl`, `/Users/${who}/Applications/AnyOwl.app`, '1'].sort())
    as(who, '~/.local/bin/anyowl uninstall --all')
    same('what they have left', has(who), '0')
    await wait(75_000) // As long as it takes AnyOwl to notice that it was thrown away.
    await one(newer)
    same('what runs', mine(), was)
  })
}
await step('it is removed for good', async () => { said('uninstall', '--all'); await none(); same('what is left', existsSync(join(home, '.anyowl')), false) })
process.exit(failed ? 1 : 0)
