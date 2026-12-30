// A computer as a person has it, with Visual Studio Code and its Copilot parts: what lies there under the name of an AI's program is not that
// program. For a computer that is thrown away after: node test/person.mjs [insiders]
import { spawn, spawnSync } from 'node:child_process'
import { existsSync, mkdtempSync, readFileSync, readdirSync, statSync } from 'node:fs'
import { homedir, tmpdir } from 'node:os'
import { join } from 'node:path'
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
const walk = (d, deep = 0) => { if (existsSync(d) && deep < 6) for (const f of readdirSync(d)) { const p = join(d, f); let s; try { s = statSync(p) } catch { continue } if (s.isDirectory()) walk(p, deep + 1); else if (/copilot/i.test(p)) { console.log('FILE', p, s.size); if (/^copilot(\.|$)/i.test(f)) found.push(p) } } }
places.forEach(p => { console.log('IN', p, existsSync(p) ? readdirSync(p).join(' ') : 'is not there'); walk(p) })
if (win) sh("[Environment]::GetEnvironmentVariable('Path','User') -split ';'", true)
for (const f of found) {
  if (statSync(f).size < 20_000) console.log(`TEXT ${f}\n${readFileSync(f, 'utf8')}\nEND`)
  for (const stdin of ['ignore', 'pipe']) {
    const began = Date.now()
    const line = f.endsWith('.ps1') ? ['pwsh', ['-NoProfile', '-File', f, '--version']] : f.endsWith('.bat') ? ['cmd', ['/c', f, '--version']] : [f, ['--version']]
    const r = await new Promise(go => {
      const p = spawn(line[0], line[1], { stdio: [stdin, 'pipe', 'pipe'] })
      let out = ''; p.stdout.on('data', d => { out += d }); p.stderr.on('data', d => { out += d })
      const late = setTimeout(() => { out += '\n(still waiting after 20 s)'; p.kill() }, 20_000)
      p.on('error', e => go({ out: String(e) })); p.on('close', c => { clearTimeout(late); go({ out, code: c }) })
    })
    console.log(`RAN ${f} --version, stdin ${stdin}: code ${r.code}, ${Date.now() - began} ms\n${r.out}\nEND`)
  }
}
process.exit(0)
