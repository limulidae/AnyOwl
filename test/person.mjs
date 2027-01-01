// A computer as a person has it, with Visual Studio Code and its Copilot parts: what lies there under the name of an AI's program is not that
// program. For a computer that is thrown away after: node test/person.mjs [insiders]
import assert from 'node:assert/strict'
import { execFileSync, spawn, spawnSync } from 'node:child_process'
import { existsSync, mkdtempSync, readFileSync, readdirSync, statSync } from 'node:fs'
import { homedir, tmpdir } from 'node:os'
import { delimiter, dirname, join } from 'node:path'
import { setTimeout as wait } from 'node:timers/promises'

const win = process.platform === 'win32', mac = process.platform === 'darwin', insiders = process.argv[2] === 'insiders'
const quality = insiders ? 'insider' : 'stable', name = insiders ? 'Microsoft VS Code Insiders' : 'Microsoft VS Code'
function sh(line, fails) {
  console.log('> ' + line)
  const r = win ? spawnSync('pwsh', ['-NoProfile', '-Command', "$ErrorActionPreference='Stop'; " + line], { stdio: ['ignore', 'inherit', 'inherit'], timeout: 600_000 }) : spawnSync('bash', ['-c', 'set -eo pipefail; ' + line], { stdio: ['ignore', 'inherit', 'inherit'], timeout: 600_000 })
  if (r.status && !fails) throw new Error(`it ended with ${r.status}: ${line}`)
}
const temp = mkdtempSync(join(tmpdir(), 'owl-person-')), at = `https://update.code.visualstudio.com/latest/${win ? 'win32-x64-user' : mac ? 'darwin-universal' : 'linux-deb-x64'}/${quality}`
let code, places
if (win) {
  sh(`curl.exe -fsSL -o '${temp}\\code.exe' '${at}'; Start-Process -Wait '${temp}\\code.exe' -ArgumentList '/VERYSILENT','/NORESTART','/MERGETASKS=!runcode,addtopath'`)
  const base = join(process.env.LOCALAPPDATA, 'Programs', name)
  code = join(base, insiders ? 'Code - Insiders.exe' : 'Code.exe')
  places = [join(base, 'bin'), join(process.env.APPDATA, insiders ? 'Code - Insiders' : 'Code', 'User', 'globalStorage')]
} else if (mac) {
  sh(`curl -fsSL -o ${temp}/code.zip '${at}' && ditto -xk ${temp}/code.zip /Applications`)
  const app = `/Applications/Visual Studio Code${insiders ? ' - Insiders' : ''}.app`
  code = join(app, 'Contents/MacOS', readdirSync(join(app, 'Contents/MacOS'))[0])
  places = [join(app, 'Contents/Resources/app/bin'), join(homedir(), 'Library/Application Support', insiders ? 'Code - Insiders' : 'Code', 'User/globalStorage')]
} else {
  sh(`curl -fsSL -o ${temp}/code.deb '${at}' && sudo apt-get install -y -q ${temp}/code.deb`)
  code = insiders ? '/usr/share/code-insiders/code-insiders' : '/usr/share/code/code'
  places = [insiders ? '/usr/share/code-insiders/bin' : '/usr/share/code/bin', join(homedir(), '.config', insiders ? 'Code - Insiders' : 'Code', 'User/globalStorage')]
}
const env = { ...process.env }
delete env.CI
const run = win || mac ? spawn(code, ['--disable-workspace-trust', temp], { env, detached: true, stdio: 'ignore' }) : spawn('xvfb-run', ['-a', code, '--no-sandbox', '--disable-gpu', '--disable-workspace-trust', temp], { env, detached: true, stdio: 'ignore' })
run.unref()
await wait(90_000)
const found = []
const walk = (d, deep = 0) => {
  if (existsSync(d) && deep < 6) for (const f of readdirSync(d)) {
    const p = join(d, f)
    let is
    try { is = statSync(p) } catch { continue }
    if (is.isDirectory()) walk(p, deep + 1)
    else if (/^copilot(\.|$)/i.test(f)) found.push(p)
  }
}
places.forEach(p => walk(p))
assert.ok(found.length, 'Visual Studio Code brings no copilot any more: this test is not needed then')
for (const f of found) {
  if (win && !f.endsWith('.exe')) continue
  const r = spawnSync(f, ['--version'], { encoding: 'utf8', input: '', timeout: 20_000 })
  console.log(`     ${f} says (${r.status}): ${(r.stdout + r.stderr).trim()}`)
}

// AnyOwl with these first on PATH, as in a terminal of Visual Studio Code.
const exe = join(temp, 'anyowl.exe')
execFileSync('go', ['build', '-o', exe, '.'], { stdio: 'inherit' })
const own = { ...process.env, ANYOWL_HOME: join(temp, 'home'), ANYOWL_NO_BROWSER: '1', ANYOWL_NO_SAMPLES: '1' }
const name_ = Object.keys(own).find(k => k.toUpperCase() === 'PATH')
own[name_] = [...new Set(found.map(dirname)), own[name_]].join(delimiter)
async function copilot() {
  execFileSync(exe, ['start'], { env: own, stdio: 'inherit' })
  try {
    const at = 'http://127.0.0.1:' + JSON.parse(readFileSync(join(temp, 'home', 'daemon.json'))).port
    const ticket = /ticket=([^&\s]+)/.exec(execFileSync(exe, ['page'], { env: own, encoding: 'utf8' }))[1]
    const { key } = await (await fetch(at + '/ui/enter', { method: 'POST', body: JSON.stringify({ ticket }) })).json()
    for (let i = 0; i < 90; i++, await wait(1000)) {
      const a = (await (await fetch(at + '/ui/state?rev=-1', { headers: { 'X-Page-Key': key } })).json()).ai.find(a => a.id === 'copilot')
      if (a.looked && !a.looking) return a.state
    }
    throw new Error('it looks for too long')
  } finally { execFileSync(exe, ['stop'], { env: own, stdio: 'inherit' }) }
}
let st = await copilot()
console.log('     AnyOwl sees', JSON.stringify(st))
assert.equal(st.found, false, 'AnyOwl takes the stand-in of Visual Studio Code for GitHub Copilot')
console.log('ok   the stand-in alone is not GitHub Copilot')
sh('npm install --global --silent --no-fund --no-audit @github/copilot')
st = await copilot()
console.log('     AnyOwl sees', JSON.stringify(st))
assert.ok(st.found && /^\d+\.\d+\.\d+$/.test(st.version) && !st.trouble, 'the real one is there, and is not used')
assert.ok(!found.includes(st.path), 'the stand-in is started in place of the real one')
console.log(`ok   the real one is used, ${st.version}, though the stand-in comes first`)
process.exit(0)
