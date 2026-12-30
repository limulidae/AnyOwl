// See watch.yml, versions.yml and adapters.yml.
//   look                 new=[{ai, version}]: what the companies gave out since, and no adapter was tested with yet
//   try <ai> <versions>  everything that attacks the adapters, with each of these versions of a program
//   install <ai…>        puts the newest version that each adapter was tested with on this computer, for the tests
//   all <ai> <from>      parts=["1.0.1 1.0.2", …]: every version since then
//   tell                 the versions that passed go into the adapters; for one that did not there is an issue
//   pages                what the companies' own pages say now about installing, beside pages.json; `pages write` writes that down
import { execFileSync, spawnSync } from 'node:child_process'
import { appendFileSync, chmodSync, cpSync, mkdtempSync, readdirSync, readFileSync, renameSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join, resolve } from 'node:path'

// Where the programs come from whose attacks run in internal/ai/cli_test.go. A program that began anew has more than one place: `from` is
// the first version there. `feed` is a company's own place, with its newest version in `latest`, and an installer that takes a version.
// `github` is a company's own repository, with a file of each version for each system.
const sources = {
  antigravity: [{ github: 'google-antigravity/antigravity-cli', newest: 'https://antigravity-cli-auto-updater-974169037036.us-central1.run.app/manifests/linux_amd64.json',
    asset: () => `agy_cli_${{ win32: 'windows', darwin: 'mac' }[process.platform] ?? 'linux'}_${process.arch}.${win ? 'zip' : 'tar.gz'}`, program: 'agy' }],
  claude: [{ npm: '@anthropic-ai/claude-code' }],
  codex: [{ npm: '@openai/codex' }],
  copilot: [{ npm: '@github/copilot' }],
  'grok-build': [{ from: '2', feed: 'https://x.ai/cli/unified', file: v => `agent-host-${v}-linux-x86_64.sha256` }, { npm: '@xai-official/grok' }],
  opencode: [{ from: '2', npm: '@opencode/cli' }, { npm: 'opencode-ai' }],
}
const win = process.platform === 'win32'
const compare = (a, b) => a.localeCompare(b, 'en', { numeric: true })
const source = (ai, v) => sources[ai].find(s => !s.from || compare(v, s.from) >= 0)
const files = ai => readdirSync(`adapters/${ai}`).sort((a, b) => compare(b, a))
const file = (ai, v) => `adapters/${ai}/` + (files(ai).find(f => compare(v, f.slice(1, -5)) >= 0) ?? files(ai).at(-1))
const read = f => JSON.parse(readFileSync(f, 'utf8'))
const run = (c, ...a) => execFileSync(c, a, { encoding: 'utf8', stdio: ['ignore', 'pipe', 'inherit'] }).trim()
const number = /^\d+(\.\d+)+$/
const get = async (url, how = 'text') => {
  for (let i = 0; ; i++) {
    const r = await fetch(url, { headers: { 'User-Agent': 'AnyOwl, which looks whether its adapters still fit' } }).catch(e => ({ ok: false, status: String(e.cause ?? e) }))
    if (r.ok) return r[how]()
    if (i === 2) throw new Error(`${url}: ${r.status}`)
    await new Promise(go => setTimeout(go, 3000))
  }
}

const newest = async s => {
  const v = s.npm ? (await get(`https://registry.npmjs.org/${s.npm}/latest`, 'json')).version : s.newest ? (await get(s.newest, 'json')).version : (await get(`${s.feed}/latest`)).trim()
  if (!number.test(v)) throw new Error(`${s.npm ?? s.github ?? s.feed}: ${v}`)
  return v
}

const every = async (ai, from) => {
  const s = source(ai, from)
  if (s.npm) return Object.keys((await get(`https://registry.npmjs.org/${s.npm}`, 'json')).versions).filter(v => number.test(v) && compare(v, from) >= 0)
  if (s.github) return [...execFileSync('git', ['ls-remote', '--tags', '--refs', `https://github.com/${s.github}`], { encoding: 'utf8' }).matchAll(/refs\/tags\/v?(\S+)/g)].map(m => m[1]).filter(v => number.test(v) && compare(v, from) >= 0).sort(compare)
  const last = await newest(s), [a, b, c] = from.split('.').map(Number), out = []
  if (!last.startsWith(`${a}.${b}.`)) throw new Error(`${ai} is at ${last}: try from ${last.replace(/\d+$/, '0')}`)
  for (let n = c; n <= Number(last.split('.')[2]); n++) if ((await fetch(`${s.feed}/${s.file(`${a}.${b}.${n}`)}`, { method: 'HEAD' })).ok) out.push(`${a}.${b}.${n}`)
  return out
}

// install puts one version into a folder of its own, and gives the place of the program.
const install = (ai, v, to) => {
  const s = source(ai, v)
  if (s.github) {
    const file = s.asset(), got = spawnSync('curl', ['-fsSL', '--retry', '3', '-o', join(to, file), `https://github.com/${s.github}/releases/download/${v}/${file}`], { encoding: 'utf8' })
    if (got.status) throw new Error('cannot be downloaded: ' + got.stderr.trim())
    // On Windows this is the system's own tar, which reads a zip too. The one of Git does not.
    execFileSync(win ? join(process.env.SystemRoot, 'System32', 'tar.exe') : 'tar', ['-xf', join(to, file), '-C', to])
    const at = readdirSync(to, { recursive: true, withFileTypes: true }).find(f => f.isFile() && /^(agy|antigravity|cli)[\w.-]*$/i.test(f.name) && !/\.(gz|zip|md|txt)$/.test(f.name))
    if (!at) throw new Error(`no program in ${file}: ${readdirSync(to, { recursive: true }).join(' ')}`)
    renameSync(join(at.parentPath, at.name), join(to, s.program + (win ? '.exe' : '')))
    if (!win) chmodSync(join(to, s.program), 0o755)
    rmSync(join(to, file))
    return to
  }
  const how = { encoding: 'utf8', env: { ...process.env, HOME: to, GROK_HOME: to, GROK_VERSION: v } }
  const got = s.npm ? spawnSync('npm', ['install', '--global', '--prefix', to, '--no-fund', '--no-audit', `${s.npm}@${v}`], { encoding: 'utf8', shell: win })
    : win ? spawnSync('powershell', ['-NoProfile', '-ExecutionPolicy', 'Bypass', '-Command', `irm ${s.feed}/install.ps1 | iex`], how)
      : spawnSync('bash', ['-c', `curl -fsSL ${s.feed}/install.sh | bash -s -- ${v}`], how)
  if (got.status) throw new Error('cannot be installed: ' + (got.stderr || got.stdout || String(got.error)).trim().split('\n')[0])
  return s.npm && win ? to : join(to, 'bin')
}

// The words of a page, as a person sees them, and the commands among them that install or update something. Numbers count for nothing.
const plain = t => (/<html/i.test(t) ? t.replace(/<(script|style)[\s\S]*?<\/\1>/gi, '\n').replace(/<\/?(p|div|li|pre|h\d|tr|td|br|button|section|figure)\b[^>]*>/gi, '\n').replace(/<[^>]+>/g, '') : t)
  .replace(/&quot;|&#34;/g, '"').replace(/&#x27;|&#39;/gi, "'").replace(/&#x3c;|&lt;/gi, '<').replace(/&gt;/g, '>').replace(/&nbsp;/g, ' ').replace(/&amp;|&#x26;|&#38;/gi, '&')
const commands = t => [...new Set([...plain(t).matchAll(/(?:^|[\s>`"|])((?:irm|iwr|curl|wget|winget|brew|npm|scoop|choco|pip3?|powershell)[ \t][^\n`<]*)/gm)]
  .map(m => m[1].replace(/\. .*/, '').trim().replace(/\d+(\.\d+)+/g, 'N'))
  .filter(c => /^(irm|iwr|curl|wget|powershell)\s.*https:.*(install|\| *(iex|sh|bash)\b)/.test(c) || /^\w+ (install|upgrade|update|add)( -[\w-]+)*( [@\w][\w@./-]*)+$/.test(c) && c.split(' ').filter(w => !w.startsWith('-')).length < 4))].sort()
const pages = () => read('.github/pages.json')
// What must stand on the page of a command that an adapter has: its address, or the name of the package.
const heart = c => c.match(/https:\/\/[^\s"'|]+/)?.[0] ?? c.match(/--id +([\w.-]+)/)?.[1] ?? c

const [, , what, ...args] = process.argv
if (what === 'look') {
  const found = []
  for (const [ai, all] of Object.entries(sources)) for (const s of all) {
    const version = await newest(s)
    if (source(ai, version) === s && !files(ai).some(f => read(`adapters/${ai}/${f}`).program.tested.includes(version))) found.push({ ai, version })
  }
  console.log('new=' + JSON.stringify(found))
} else if (what === 'all') {
  const [ai, from, most = '12'] = args, all = await every(ai, from)
  const parts = Array.from({ length: Math.min(all.length, Number(most)) }, () => [])
  all.forEach((v, i) => parts[i % parts.length].push(v))
  console.log('parts=' + JSON.stringify(parts.map(p => p.join(' '))))
} else if (what === 'install') {
  for (const ai of args) {
    const v = read(`adapters/${ai}/${files(ai)[0]}`).program.tested.at(-1), at = install(ai, v, mkdtempSync(join(tmpdir(), 'program-')))
    console.log(`${ai} ${v}: ${at}`)
    if (process.env.GITHUB_PATH) appendFileSync(process.env.GITHUB_PATH, at + '\n')
  }
} else if (what === 'try') {
  const [ai, ...versions] = args
  // Also with the inside of each AnyOwl that is out: it gets the adapters of today, and the tests.
  const trees = (process.env.TREES ?? '.').split(' ').map(t => ({ name: t === '.' ? 'now' : t.split(/[\\/]/).at(-1), at: resolve(t), tests: join(mkdtempSync(join(tmpdir(), 'tests-')), 'tests.exe') }))
  for (const t of trees) {
    if (t.name !== 'now') {
      for (const p of ['internal/standin', 'internal/ai/cli_test.go', 'pack/adapters/reads']) cpSync(p, join(t.at, p), { recursive: true })
      // What it cannot read comes to it without the newest words, as in the file that is given out.
      const older = mkdtempSync(join(tmpdir(), 'older-')), unread = d => execFileSync('go', ['run', './pack/adapters/reads', d], { cwd: t.at, encoding: 'utf8', stdio: ['ignore', 'pipe', 'ignore'] }).split('\n').filter(Boolean)
      execFileSync('go', ['run', './pack/adapters', 'older', older], { stdio: 'inherit' })
      const no = unread(resolve('adapters')), never = unread(older)
      for (const f of readdirSync(older, { recursive: true }).filter(f => f.endsWith('.json')).map(f => f.replaceAll('\\', '/'))) {
        if (!no.includes(f)) cpSync(join('adapters', f), join(t.at, 'adapters', f))
        else if (!never.includes(f)) cpSync(join(older, f), join(t.at, 'adapters', f))
      }
    }
    execFileSync('go', ['test', '-c', '-o', t.tests, './internal/ai'], { cwd: t.at, stdio: 'inherit' })
  }
  let bad = false
  for (const v of versions.flatMap(v => v.split(' '))) {
    const to = mkdtempSync(join(tmpdir(), 'program-')), result = (t, words) => console.log(`RESULT ${process.platform} ${ai} ${v}${t.name === 'now' ? '' : ' in AnyOwl ' + t.name}: ${words}`)
    let at
    try { at = install(ai, v, to) } catch (e) { bad = true; result({ name: 'now' }, e.message); continue }
    for (const t of trees) {
      const r = spawnSync(t.tests, ['-test.v', '-test.run', `/^${ai}$`, '-test.skip', '^TestUsage$', '-test.timeout', '10m'], { cwd: join(t.at, 'internal/ai'), encoding: 'utf8', env: { ...process.env, ANYOWL_TEST_PATH: at }, maxBuffer: 1 << 28 })
      const out = r.stdout + r.stderr, wrong = [...out.matchAll(/--- FAIL: (\S+)/g)].map(m => m[1]), passed = [...out.matchAll(/--- PASS: (\S+\/\S+)/g)].length, good = r.status === 0 && passed > 0
      if (!good) console.log(`::group::${v}\n${out.split('\n').filter(l => !/^=== /.test(l)).map(l => l.slice(0, 2000)).join('\n').slice(-20000)}\n::endgroup::`)
      result(t, good ? `passed ${passed}` : `NOT ${wrong.join(' ') || 'ended ' + r.status}`)
      bad ||= !good
    }
    rmSync(to, { recursive: true, force: true, maxRetries: 5 })
  }
  process.exit(bad ? 1 : 0)
} else if (what === 'pages') {
  const had = pages(), wrong = []
  for (const [ai, p] of Object.entries(had)) {
    const only = new RegExp(p.only ?? ''), now = [...new Set((await Promise.all(p.pages.map(u => get(u)))).flatMap(commands))].filter(c => only.test(c)).sort()
    const say = (words, list) => list.length && wrong.push(`${ai}: ${words}\n${list.map(c => '    ' + c).join('\n')}`)
    say('gone from the page', p.commands.filter(c => !now.includes(c)))
    say('new on the page', now.filter(c => !p.commands.includes(c)))
    p.commands = now
    for (const f of files(ai).slice(0, 1)) {
      const a = read(`adapters/${ai}/${f}`), ours = Object.values(a.install ?? {})
      say('the adapter has it, and the page does not', [...new Set(ours.filter(c => !(p.known ?? []).includes(heart(c)) && !now.some(n => n.includes(heart(c)))))])
    }
  }
  if (args[0] === 'write') writeFileSync('.github/pages.json', JSON.stringify(had, null, 2) + '\n')
  console.log(wrong.join('\n') || 'The pages say what they said.')
  if (args[0] === 'tell' && wrong.length) issue('A company changed how its program is installed', `${wrong.join('\n\n')}\n\nLook at the page, change the adapter if it needs it, and then: \`node .github/watch.mjs pages write\``)
} else if (what === 'tell') {
  // A version passed when it did on every computer.
  const jobs = JSON.parse(run('gh', 'api', `repos/${process.env.GITHUB_REPOSITORY}/actions/runs/${process.env.GITHUB_RUN_ID}/jobs?per_page=100`)).jobs
  const found = JSON.parse(process.env.NEW).map(n => ({ ...n, passed: (l => l.length > 0 && l.every(j => j.conclusion === 'success'))(jobs.filter(j => j.name.startsWith(`${n.ai} ${n.version} `))) }))
  const good = found.filter(n => n.passed), names = l => l.map(n => `${n.ai} ${n.version}`).join(', ')
  if (good.length) {
    for (const n of good) {
      const at = file(n.ai, n.version), text = readFileSync(at, 'utf8')
      writeFileSync(at, text.replace(/"tested": \[(.*?)\]/, (_, l) => `"tested": [${l ? l + ', ' : ''}"${n.version}"]`))
    }
    run('git', 'config', 'user.name', 'github-actions[bot]')
    run('git', 'config', 'user.email', '41898282+github-actions[bot]@users.noreply.github.com')
    run('git', 'commit', '-qam', `Tested with ${names(good)}\n\nEverything that attacks the adapters passed with it on Linux, Windows and a Mac: ${process.env.RUN}`)
    run('git', 'pull', '-q', '--rebase', 'origin', 'main')
    run('git', 'push', '-q', 'origin', 'HEAD:main')
    // What a workflow pushes begins no other workflow, and a release asks whether these have passed (pack/ready.sh).
    for (const w of ['test', 'store', 'apple', 'keys', 'adapters']) run('gh', 'workflow', 'run', `${w}.yml`, '--ref', 'main')
  }
  for (const n of found.filter(n => !n.passed)) issue(`An adapter does not hold ${n.ai} ${n.version}`, `The tests failed with the new version: ${process.env.RUN}\n\nUntil an adapter fits, people who have that version are told that it is too new, unless its own check passes.`)
}

function issue(title, body) {
  const open = JSON.parse(run('gh', 'issue', 'list', '--state', 'open', '--json', 'title', '--limit', '100'))
  if (!open.some(i => i.title === title)) run('gh', 'issue', 'create', '--title', title, '--body', body)
}
