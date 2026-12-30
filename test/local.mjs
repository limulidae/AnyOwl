// Installs a program for models on one's own computer as its owner says, puts two or three small models into it, one of them for something
// else than answering, and compares what AnyOwl shows and gives to apps with the program's own list. For a computer that is thrown away
// after: node test/local.mjs ollama
import assert from 'node:assert/strict'
import { execFileSync, spawn, spawnSync } from 'node:child_process'
import { existsSync, mkdtempSync, openSync, readFileSync } from 'node:fs'
import { homedir, tmpdir } from 'node:os'
import { delimiter, join } from 'node:path'
import { setTimeout as wait } from 'node:timers/promises'

const id = process.argv[2], sys = { win32: 'windows', darwin: 'mac', linux: 'linux' }[process.platform]
const adapter = JSON.parse(readFileSync(`adapters/${id}/api.json`)), base = adapter.address, root = base.replace(/(\/engines)?\/v1$/, '')
const temp = mkdtempSync(join(tmpdir(), 'owl-local-')), log = join(temp, 'server.log')
process.env.PATH = [join(homedir(), '.lmstudio', 'bin'), join(homedir(), '.local', 'bin'), '/opt/homebrew/bin', process.env.PATH].join(delimiter)

// One line for the system's own shell, in full view.
function sh(line, fails) {
  console.log('> ' + line)
  const r = sys === 'windows' ? spawnSync('pwsh', ['-NoProfile', '-Command', "$ErrorActionPreference='Stop'; " + line], { encoding: 'utf8', stdio: ['ignore', 'pipe', 'inherit'], timeout: 900_000 }) : spawnSync('bash', ['-c', 'set -eo pipefail; ' + line], { encoding: 'utf8', stdio: ['ignore', 'pipe', 'inherit'], timeout: 900_000 })
  const out = (r.stdout || '').trim()
  console.log(out.split(/[\r\n]+/).slice(-15).join('\n').slice(-3000))
  if (r.status && !fails) throw new Error(`it ended with ${r.status}: ${line}`)
  return out
}
function serve(...command) {
  console.log('> ' + command.join(' ') + ' &')
  const to = openSync(log, 'a')
  spawn(command[0], command.slice(1), { detached: true, stdio: ['ignore', to, to] }).unref()
}
const get = async at => {
  try {
    const r = await fetch(at, { signal: AbortSignal.timeout(20_000) })
    const text = await r.text()
    try { return JSON.parse(text) } catch { return { status: r.status, text: text.slice(0, 500) } }
  } catch (e) { return { failed: String(e.cause || e) } }
}
async function until(what, is, seconds = 120) {
  for (let i = 0; i < seconds; i++) { const v = await is(); if (v) return v; await wait(1000) }
  console.log(existsSync(log) ? readFileSync(log, 'utf8').slice(-4000) : '')
  throw new Error('it took too long: ' + what)
}
const raw = {}
const keep = (name, v) => { raw[name] = v; console.log(`RAW ${id}-${sys} ${name} ${typeof v === 'string' ? JSON.stringify(v) : JSON.stringify(v)}`) }

const install = adapter.install?.[sys]
const programs = {
  ollama: {
    async start() {
      sh(install)
      if ((await get(root + '/api/version')).failed) serve('ollama', 'serve')
      await until('Ollama', async () => (await get(root + '/api/version')).version)
      for (const m of ['qwen2.5:0.5b', 'all-minilm']) sh('ollama pull ' + m)
    },
    async lists() {
      keep('tags', await get(root + '/api/tags')); keep('ps', await get(root + '/api/ps')); keep('list', sh('ollama list'))
      for (const m of raw.tags.models) {
        const show = await (await fetch(root + '/api/show', { method: 'POST', body: JSON.stringify({ model: m.name }) })).json()
        keep('show ' + m.name, { capabilities: show.capabilities, details: show.details })
      }
      return raw.tags.models.filter(m => raw['show ' + m.name].capabilities.includes('completion')).map(m => m.name)
    },
  },
  lmstudio: {
    async start() {
      sh(sys === 'windows' ? 'irm https://lmstudio.ai/install.ps1 | iex' : 'curl -fsSL https://lmstudio.ai/install.sh | bash')
      sh('lms --version', true)
      sh('lms daemon up')
      for (const m of ['Qwen/Qwen2.5-0.5B-Instruct-GGUF', 'ggml-org/SmolVLM-256M-Instruct-GGUF']) sh(`lms get https://huggingface.co/${m} --yes`)
      sh('lms server start')
      await until('LM Studio', async () => (await get(base + '/models')).data)
      sh('lms load qwen2.5-0.5b-instruct --yes')
    },
    async lists() {
      keep('api-v0', await get(root + '/api/v0/models')); keep('api-v1', await get(root + '/api/v1/models'))
      keep('lms-ls', sh('lms ls', true)); keep('lms-ls-json', JSON.parse(sh('lms ls --json', true) || 'null')); keep('lms-ps-json', JSON.parse(sh('lms ps --json', true) || 'null'))
      if (sys === 'linux') {
        sh('ls -la ~/.lmstudio/models/*/*; cat ~/.lmstudio/settings.json || true; ls ~/.lmstudio ~/.lmstudio/.internal', true)
        sh('mv ~/.lmstudio/models/Qwen ~/gone', true)
        await wait(8000)
        for (const v of ['v0', 'v1']) keep('without-file-' + v, await get(root + `/api/${v}/models`))
        keep('without-file-openai', await get(base + '/models')); keep('without-file-ls', sh('lms ls', true)); keep('without-file-ps', sh('lms ps', true))
        sh('mv ~/gone ~/.lmstudio/models/Qwen'); await wait(8000)
      }
      return (raw['api-v1'].models || []).filter(m => m.type === 'llm').map(m => m.key)
    },
  },
  llamacpp: {
    async start() {
      sh(install)
      sh('llama --help', true)
      sh('llama serve --help | head -60', true)
      for (const m of ['ggml-org/Qwen3-0.6B-GGUF', 'ggml-org/embeddinggemma-300M-GGUF']) sh(`llama download -hf ${m}`, true)
      serve('llama', 'serve')
      await until('llama.cpp', async () => (await get(base + '/models')).data)
    },
    async lists() { keep('props', await get(root + '/props')); keep('models', await get(root + '/models')); return null },
  },
  localai: {
    async start() {
      sh(install)
      serve('local-ai', 'run', 'qwen3-0.6b', 'nomic-embed-text-v1.5')
      await until('LocalAI', async () => ((await get(base + '/models')).data || []).length > 1, 600)
    },
    async lists() { keep('capabilities', await get(root + '/api/models/capabilities')); keep('models-api', await get(root + '/models')); keep('swagger', ((await get(root + '/swagger/doc.json')).paths || {}) && Object.keys((await get(root + '/swagger/doc.json')).paths || {})); keep('list', sh('local-ai models list | grep -i installed', true)); return null },
  },
  'docker-model-runner': {
    async start() {
      sh('sudo install -m 0755 -d /etc/apt/keyrings && sudo curl -fsSL https://download.docker.com/linux/ubuntu/gpg -o /etc/apt/keyrings/docker.asc && . /etc/os-release && echo "deb [signed-by=/etc/apt/keyrings/docker.asc] https://download.docker.com/linux/ubuntu $VERSION_CODENAME stable" | sudo tee /etc/apt/sources.list.d/docker.list && sudo apt-get update -q && sudo apt-get install -y -q docker-model-plugin')
      for (const m of ['ai/smollm2:135M-Q4_K_M', 'ai/all-minilm']) sh('docker model pull ' + m, true)
      await until('Docker Model Runner', async () => (await get(base + '/models')).data)
    },
    async lists() { keep('models-api', await get(root + '/models')); keep('list-json', sh('docker model list --json', true)); keep('list', sh('docker model list', true)); keep('ps', sh('docker model ps', true)); return null },
  },
  vllm: {
    async start() {
      sh('docker run -d --name vllm -p 8000:8000 --ipc=host -e VLLM_CPU_KVCACHE_SPACE=1 vllm/vllm-openai-cpu:latest --model HuggingFaceTB/SmolLM2-135M-Instruct --dtype float32 --max-model-len 2048')
      await until('vLLM', async () => (await get(base + '/models')).data, 900).catch(e => { sh('docker logs --tail 60 vllm 2>&1', true); throw e })
    },
    async lists() { return null },
  },
  'mlx-lm': {
    async start() {
      sh('python3 -m venv ~/mlx && ~/mlx/bin/pip install -q mlx-lm')
      serve(join(homedir(), 'mlx/bin/mlx_lm.server'), '--model', 'mlx-community/SmolLM2-135M-Instruct', '--port', '8080')
      await until('MLX LM', async () => (await get(base + '/models')).data, 300)
    },
    async lists() { return null },
  },
  lemonade: {
    async start() {
      sh('sudo add-apt-repository -y ppa:lemonade-team/stable && sudo apt-get install -y -q lemonade-server')
      sh('dpkg -L lemonade-server | grep bin/; lemonade --help; systemctl status lemonade-server --no-pager | head -5', true)
      await until('Lemonade', async () => (await get(base + '/models')).data).catch(async () => { serve('lemond'); await until('Lemonade', async () => (await get(base + '/models')).data) })
      keep('all', ((await get(base + '/models?show_all=true')).data || []).map(m => [m.id, m.size, m.labels, m.recipe]))
      for (const m of ['Qwen3-0.6B-GGUF', 'nomic-embed-text-v1-GGUF']) sh('lemonade pull ' + m, true)
    },
    async lists() { keep('health', await get(root + '/v1/health')); keep('list', sh('lemonade list --downloaded', true)); return null },
  },
}

const p = programs[id]
await p.start()
keep('v1-models', await get(base + '/models'))
const own = await p.lists()

// The same through AnyOwl.
const exe = join(temp, 'anyowl.exe')
process.env.ANYOWL_HOME = join(temp, 'home')
process.env.ANYOWL_NO_BROWSER = '1'
execFileSync('go', ['build', '-o', exe, '.'], { stdio: 'inherit' })
execFileSync(exe, ['start'], { stdio: 'inherit' })
try {
  const at = 'http://127.0.0.1:' + JSON.parse(readFileSync(join(temp, 'home', 'daemon.json'))).port
  const ticket = /ticket=([^&\s]+)/.exec(execFileSync(exe, ['page'], { encoding: 'utf8' }))[1]
  const { key } = await (await fetch(at + '/ui/enter', { method: 'POST', body: JSON.stringify({ ticket }) })).json()
  const page = (method, path, body) => fetch(at + path, { method, headers: { 'X-Page-Key': key }, body: body && JSON.stringify(body) })
  const ai = await until(adapter.name + ' in AnyOwl', async () => { const a = (await (await page('GET', '/ui/state?rev=-1')).json()).ai.find(a => a.id === id); return a.state.found && a }, 60)
  const { token } = await (await page('POST', '/ui/apps', { name: 'Test' })).json()
  const app = await (await fetch(at + '/openai/v1/models', { headers: { Authorization: 'Bearer ' + token } })).json()
  keep('anyowl', { models: ai.state.models, usual: ai.state.usual, ready: ai.ready, app: app.data })
  const chat = await (await fetch(at + '/openai/v1/chat/completions', { method: 'POST', headers: { Authorization: 'Bearer ' + token }, body: JSON.stringify({ model: 'default', messages: [{ role: 'user', content: 'Say hello.' }] }) })).json()
  keep('answer', chat)
  if (own) {
    assert.deepEqual(ai.state.models.map(m => m.id).sort(), own.sort(), 'the page shows other models than the program')
    console.log('ok   the same models: ' + own.join(', '))
  }
  assert.ok(chat.choices?.[0]?.message?.content, 'it gives no answer')
  console.log('ok   it answers')
} finally {
  execFileSync(exe, ['stop'], { stdio: 'inherit' })
}
process.exit(0)
