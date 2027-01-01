// A phone asks the AI on the person's computer, the whole way: the real meeting point as Cloudflare runs it (wrangler dev), AnyOwl, its
// page, and the phone's page, in a real browser. Pictures of every state go to test/pictures. A program that plays Claude Code takes the
// place of the AI. With MEET, the address of a meeting point that runs already, it takes that one.
// Run: npm install --no-save playwright-core@1.63.0 wrangler@4.177.0 && node test/phone.mjs
import { spawn, execFileSync } from 'node:child_process'
import { chmodSync, copyFileSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import { tmpdir } from 'node:os'
import { join, resolve } from 'node:path'
import assert from 'node:assert/strict'
import { chromium } from 'playwright-core'

const root = mkdtempSync(join(tmpdir(), 'AnyOwl-')), pictures = resolve('test/pictures'), win = process.platform === 'win32', programs = join(root, 'programs')
const exe = join(root, win ? 'anyowl.exe' : 'anyowl'), port = 8700 + process.pid % 200, meet = process.env.MEET || `http://127.0.0.1:${port}`
const env = { ...process.env, ANYOWL_HOME: join(root, 'home'), ANYOWL_NO_BROWSER: '1', ANYOWL_NO_SAMPLES: '1', ANYOWL_MEET: meet, PATH: programs + (win ? ';' : ':') + process.env.PATH }
for (const d of [programs, pictures]) mkdirSync(d, { recursive: true })
const wait = ms => new Promise(r => setTimeout(r, ms)), run = [], wrong = []
const owl = (...args) => execFileSync(exe, args, { env, encoding: 'utf8' })
const page_ = l => JSON.parse(readFileSync(`internal/web/page/words/${l}.json`, 'utf8')).page, english = page_('en'), chinese = page_('zh-TW'), here = JSON.parse(readFileSync('meet/page/words/en.json', 'utf8'))
const put = (words, v = {}) => words.replace(/\{(\w+)\}/g, (_, k) => v[k]), say = (key, v) => put(english[key], v), tells = (key, v) => put(here[key], v)

execFileSync('go', ['build', '-o', exe, '.'], { stdio: 'inherit' })
execFileSync('node', ['meet/build.mjs'])
// On Windows a program is found by its ending: there an AI of its own answers, in the format of Ollama.
let ai = 'Claude'
if (win) {
  execFileSync('go', ['build', '-o', join(root, 'standin.exe'), './test/standin'], { stdio: 'inherit' })
  run.push(spawn(join(root, 'standin.exe'), ['127.0.0.1:11434', 'seeds', '<<say Peas and broad beans go in first, five centimetres deep.>>', 'tea', '<<say It is warm, it is a reason to stop, and it asks nothing of you.>>'], { stdio: 'inherit', env: { ...process.env, MODELS: 'gemma-small' } }))
  ai = 'Ollama'
} else { copyFileSync('test/pretend/claude', join(programs, 'claude')); chmodSync(join(programs, 'claude'), 0o755) }

const point = () => {
  const wrangler = join(createRequire(import.meta.url).resolve('wrangler/package.json'), '../bin/wrangler.js')
  const p = spawn(process.execPath, [wrangler, 'dev', '--config', 'meet/wrangler.jsonc', '--port', String(port), '--ip', '127.0.0.1', '--inspector-port', '0'], { env: { ...process.env, WRANGLER_SEND_METRICS: 'false', CI: '1' }, stdio: ['ignore', 'pipe', 'pipe'], detached: !win })
  p.said = ''
  for (const s of [p.stdout, p.stderr]) s.on('data', d => { p.said += d })
  return p
}
const end = p => { try { win ? execFileSync('taskkill', ['/pid', String(p.pid), '/T', '/F']) : process.kill(-p.pid, 'SIGKILL') } catch { /* Gone. */ } }
const up = async () => { for (let i = 0; i < 240; i++) { if (await fetch(meet).then(r => r.ok, () => false)) return; await wait(250) } throw new Error('the meeting point does not start') }
const there = process.env.MEET ? { said: '' } : point()
let failed
const browser = await chromium.launch(process.env.BROWSER ? { executablePath: process.env.BROWSER, args: ['--no-sandbox', '--headless=new', '--no-proxy-server'] } : { channel: 'chrome' })
try {
  await up()
  const watch = (p, name) => { p.on('pageerror', e => wrong.push(`${name}: ${e.message}`)); p.on('console', m => { if (m.type() === 'error' && !/40[0-9]|ERR_CONN|ERR_INTERNET|Failed to load/.test(m.text())) wrong.push(`${name}: ${m.text()}`) }) }
  const desk = await browser.newContext({ viewport: { width: 1180, height: 860 }, locale: 'en-US', reducedMotion: 'reduce' }), page = await desk.newPage()
  const phones = await browser.newContext({ viewport: { width: 390, height: 760 }, deviceScaleFactor: 2, isMobile: true, hasTouch: true, locale: 'en-US', reducedMotion: 'reduce', userAgent: 'Mozilla/5.0 (iPhone; CPU iPhone OS 26_2 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/26.2 Mobile/15E148 Safari/604.1' })
  for (const c of [desk, phones]) c.setDefaultTimeout(20_000)
  await phones.addInitScript(() => { window.peers = []; const P = RTCPeerConnection; window.RTCPeerConnection = class extends P { constructor(...a) { super(...a); window.peers.push(this) } } })
  watch(page, 'the page')
  const shot = async (name, p) => {
    const big = p === page, all = big ? [['', 'light'], ['zh-', 'light'], ['dark-', 'dark']] : [['', 'light'], ['dark-', 'dark']]
    for (const [kind, scheme] of all) {
      if (big) await p.evaluate(l => speak(l).then(draw), kind === 'zh-' ? 'zh-TW' : 'en')
      await p.emulateMedia({ colorScheme: scheme })
      await wait(500)
      const wide = await p.evaluate(() => document.documentElement.scrollWidth - innerWidth)
      if (wide > 0) wrong.push(`${name} is ${wide} px too wide`)
      await p.screenshot({ path: join(pictures, `phone-${name}-${kind}${big ? 'desktop' : 'phone'}.jpg`), type: 'jpeg', quality: 70 })
      if (big && kind !== 'dark-') { await p.setViewportSize({ width: 390, height: 844 }); await wait(200); await p.screenshot({ path: join(pictures, `phone-${name}-${kind}narrow.jpg`), type: 'jpeg', quality: 70 }); await p.setViewportSize({ width: 1180, height: 860 }) }
    }
    if (big) await p.evaluate(() => speak('en').then(draw))
    await p.emulateMedia({ colorScheme: 'light' })
  }
  const press = (name, p = page) => p.getByRole('button', { name, exact: true }).click()
  const state = () => page.evaluate(() => fetch('/ui/state?rev=-1', { headers: { 'X-Page-Key': localStorage.getItem('key') } }).then(r => r.json()))

  await page.goto(owl('page').split('\n')[0])
  await page.getByRole('heading', { name: say('home.ready_one') }).or(page.getByRole('heading', { name: say('home.found', { name: ai }) })).first().waitFor({ timeout: 40_000 })
  assert.equal((await state()).phone.code, null, 'nothing is open before the person asks for it')

  // The person asks for a code. What the picture holds opens on the phone.
  const code = async () => {
    await page.locator('.side.apps').getByRole('button', { name: say('new.title') }).click()
    await page.getByRole('button', { name: say('phone.title') }).click()
    await page.locator('.qr').waitFor()
    return (await state()).phone.code
  }
  const first = await code()
  assert.match(first.address, new RegExp(`^${meet}/#[A-Z2-9]{10}$`))
  await page.getByText(first.code.slice(0, 5) + '-' + first.code.slice(5)).waitFor()
  await shot('1-code', page)
  const phone = await phones.newPage()
  watch(phone, 'the phone')
  await phone.goto(meet)
  await phone.getByRole('heading', { name: tells('start.title') }).waitFor()
  await shot('0-start', phone)
  await phone.goto(first.address)
  await phone.getByRole('heading', { name: /^Press Allow on / }).waitFor()
  assert.equal(new URL(phone.url()).hash, '', 'the code does not stay in the address')
  await shot('2-press-allow', phone)
  await page.getByRole('heading', { name: say('link.title', { app: here.name }) }).waitFor()
  await page.getByText(say('app.phone', { phone: 'iPhone' })).waitFor()
  await shot('3-asks', page)
  await press(say('link.allow'))
  await phone.getByRole('heading', { name: tells('empty.title') }).waitFor()
  await page.getByRole('heading', { name: say('link.done', { app: here.name }) }).waitFor()
  await shot('4-connected', page)
  await shot('5-connected', phone)
  await press(say('done'))

  // It asks, and the answer comes as it is written.
  const ask = async (text, p = phone) => { await p.getByPlaceholder(tells('ask')).fill(text); await press(tells('send'), p) }
  await ask('Which seeds go in first?')
  if (!win) await page.locator('.thing.app .light.busy').waitFor() // The AI there answers in no time.
  if (!win) { await wait(1200); await shot('6-asking', page) }
  await phone.locator('.answer', { hasText: 'five centimetres deep' }).waitFor()
  await phone.locator('.by').waitFor({ timeout: 30_000 })
  await shot('7-answered', phone)

  // The same code does not work a second time, and the phone that has it is not disturbed.
  const other = await (await browser.newContext({ viewport: { width: 390, height: 760 }, locale: 'en-US' })).newPage()
  await other.goto(first.address)
  await other.getByRole('heading', { name: 'This code does not work any more.' }).waitFor()
  await shot('8-old-code', other)

  // The phone's page was closed. When it is opened again it needs no code.
  await phone.close()
  await page.getByText(say('state.resting')).waitFor({ timeout: 40_000 })
  await shot('9-resting', page)
  const again = await phones.newPage()
  watch(again, 'the phone again')
  await again.goto(meet)
  await again.getByRole('heading', { name: tells('empty.title') }).waitFor()
  await ask('Why tea?', again)
  await again.locator('.answer', { hasText: 'reason to stop' }).waitFor()

  // The line breaks in the middle of an answer. It is built again by itself, and the answer is whole and asked once.
  const before = (await state()).apps[0].today
  await ask('More about seeds', again)
  await wait(win ? 50 : 1900)
  await again.evaluate(() => { for (const p of window.peers) p.close() })
  await again.locator('.by').nth(1).waitFor({ timeout: 40_000 })
  assert.equal((await state()).apps[0].today, before + 1)

  // Whoever has the address of the room and no key gets nothing.
  const { apps: [app] } = await state()
  assert.equal(app.kind, 'phone')
  assert.equal(app.secret, undefined)
  assert.equal(JSON.stringify(await state()).includes('phone.key'), false)

  // The computer is off, and comes back.
  owl('stop')
  await again.reload()
  await again.getByRole('heading', { name: 'Your computer does not answer.' }).waitFor({ timeout: 40_000 })
  await shot('10-computer-off', again)
  owl('start')
  await wait(1500)
  await press(tells('again'), again)
  await again.getByRole('heading', { name: tells('empty.title') }).or(again.locator('.asked')).first().waitFor({ timeout: 40_000 })

  // The person removes it. The phone hears so at once, and its next try gets nothing.
  await page.goto(owl('page').split('\n')[0])
  await page.locator('.thing.app .open').first().click()
  await shot('11-app', page)
  await press(say('remove'))
  await press(say('remove'))
  await page.getByText(say('new.words')).waitFor()
  await again.getByRole('heading', { name: tells('wrong.not_linked') }).waitFor()
  await shot('12-removed', again)
  await again.reload()
  await again.getByRole('heading', { name: tells('start.title') }).waitFor()

  console.log('ok   a phone asks the AI on the computer')
} catch (e) {
  failed = e
  for (const c of browser.contexts()) for (const [i, p] of c.pages().entries()) await p.screenshot({ path: join(pictures, `phone-failed-${browser.contexts().indexOf(c)}-${i}.jpg`), type: 'jpeg' }).catch(() => {})
  console.error(there.said.slice(-3000))
} finally {
  try { owl('stop') } catch { /* It does not run. */ }
  await browser.close()
  end(there)
  for (const p of run) p.kill()
  await wait(300)
  rmSync(root, { recursive: true, force: true, maxRetries: 5 })
}
if (failed) throw failed
if (wrong.length) { console.error([...new Set(wrong)].join('\n')); process.exit(1) }
process.exit(0)
