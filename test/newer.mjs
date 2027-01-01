// A newer AnyOwl is not replaced by an older one without a word: node test/newer.mjs, on a computer that is thrown away. The public one is
// installed with its line, one is built from this code over it, and then the line is run again: with nobody to answer, and with a yes.
import { execFileSync, spawnSync } from 'node:child_process'
import { readFileSync, writeFileSync } from 'node:fs'
import { homedir, tmpdir } from 'node:os'
import { join } from 'node:path'

if (!process.env.CI) throw Error('this is for a computer that may be thrown away')
const win = process.platform === 'win32', mac = process.platform === 'darwin'
const git = (...a) => execFileSync('git', ['-c', 'user.name=Test', '-c', 'user.email=test@example.com', ...a], { encoding: 'utf8' }).trim()
git('checkout', '-q', '-B', 'main')
if (git('status', '--porcelain')) { git('add', '-A'); git('commit', '-qm', 'what is tried') }
const env = { ...process.env, ANYOWL_NO_BROWSER: '1', ANYOWL_NO_SAMPLES: '1', ANYOWL_REPO: process.cwd(), ANYOWL_CODE: join(tmpdir(), 'anyowl-code') }
const owl = win ? join(process.env.LOCALAPPDATA, 'Programs', 'AnyOwl', 'anyowl.exe') : join(homedir(), '.local', 'bin', 'anyowl')
const version = () => execFileSync(owl, ['version'], { encoding: 'utf8' }).trim().replace('anyowl ', '')
const listed = () => win ? spawnSync('powershell', ['-NoProfile', '-Command', "('HKCU:', 'HKLM:' | ForEach-Object { Get-ItemProperty \"$_\\Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall\\*\" -ErrorAction SilentlyContinue } | Where-Object DisplayName -eq 'AnyOwl').DisplayVersion"], { encoding: 'utf8' }).stdout.trim().split(/\r?\n/).filter(Boolean) : []
function run(file, yes) {
  let r
  if (win) {
    const at = join(tmpdir(), 'line-' + file)
    writeFileSync(at, readFileSync(file, 'utf8').replace('function Yes($question) {', m => yes ? m + ' Say $question; return $true;' : m))
    r = spawnSync('powershell', ['-NoProfile', '-ExecutionPolicy', 'Bypass', '-Command', `Get-Content -Raw '${at}' | iex`], { env, encoding: 'utf8' })
  } else if (yes) { // In a terminal, as a person has it.
    const line = `cat ${file} | sh`
    r = spawnSync('sh', ['-c', mac ? `(sleep 25; echo y; sleep 20) | script -q /dev/null sh -c '${line}'` : `(sleep 25; echo y; sleep 20) | script -qec '${line}' /dev/null`], { env: { ...env, CI: '' }, encoding: 'utf8' })
  } else r = spawnSync('sh', ['-c', `cat ${file} | sh`], { env, encoding: 'utf8', stdio: ['ignore', 'pipe', 'pipe'] })
  const said = r.stdout + r.stderr
  console.log(`== ${file}${yes ? ', yes' : ''}: ${r.status}\n${said}`)
  if (r.status) throw Error(`${file} ended with ${r.status}`)
  return said
}
const is = (yes, what) => { if (!yes) throw Error(what); console.log('ok ', what) }
const line = win ? 'install.ps1' : 'install.sh', build = win ? 'build.ps1' : 'build.sh'
const pause = s => new Promise(done => setTimeout(done, s * 1000))

is(!/newer/.test(run(line)), 'the first time nothing is asked')
const open = version()
is(!/is newer/.test(run(line)) && version() === open, 'where the public one is, nothing is asked')
run(build)
const code = version()
is(code.startsWith('code-'), 'the one from the code is in its place')
await pause(3)
if (win) { console.log(listed()); is(listed().length === 1 && listed()[0].includes(code.split('-').pop()), "Windows' list says which one runs") }
const said = run(line)
is(/is newer/.test(said) && /Nothing was changed/.test(said) && version() === code, 'with nobody to answer, the newer one stays')
is(/Replace it/.test(run(line, true)) && version() === open, 'who says yes gets the public one')
await pause(3)
if (win) { console.log(listed()); is(listed().length === 1 && listed()[0] === open, "Windows' list says it again") }
if (win) {
  run(build)
  await pause(3)
  const id = spawnSync('powershell', ['-NoProfile', '-Command', "$p = (Get-ItemProperty HKCU:\\Software\\AnyOwl).Product; (Start-Process msiexec.exe -PassThru -Wait -ArgumentList \"/x $p /qn /norestart\").ExitCode; Test-Path \"$env:LOCALAPPDATA\\Programs\\AnyOwl\\anyowl.exe\""], { encoding: 'utf8' }).stdout.trim()
  is(/^0\s+False$/.test(id) && !listed().length, "removed from Windows' list, it is gone: " + id)
}
