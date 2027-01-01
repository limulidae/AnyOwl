// What goes over the lines on the person's page, in a real browser: which way, for which app, and that nothing runs while nothing goes.
// The apps, the AIs and their questions are made up. Pictures go to test/pictures, and with RECORD=1 a short film. Run: node test/flow.mjs
import { spawn, execFileSync } from 'node:child_process'
import { mkdirSync, mkdtempSync, readdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join, resolve } from 'node:path'
import assert from 'node:assert/strict'
import { chromium } from 'playwright-core'

const root = mkdtempSync(join(tmpdir(), 'AnyOwl-')), pictures = resolve('test/pictures'), win = process.platform === 'win32'
const exe = join(root, win ? 'anyowl.exe' : 'anyowl'), home = join(root, 'home')
const env = { ...process.env, ANYOWL_HOME: home, ANYOWL_NO_BROWSER: '1', ANYOWL_NO_SAMPLES: '1' }
for (const d of [home, pictures]) mkdirSync(d, { recursive: true })
execFileSync('go', ['build', '-o', exe, '.'], { stdio: 'inherit' })
const owl = (...args) => execFileSync(exe, args, { env, encoding: 'utf8' }), wait = ms => new Promise(r => setTimeout(r, ms))
const app = (id, name, more) => ({ id, name, kind: 'local', token: 'x' + id, paused: false, rights: { commands: 'no', folders: [], most: 100 }, since: '2026-12-01T10:00:00Z', used: { day: '', count: 0 }, ...more })
// They were connected before apps had a colour.
writeFileSync(join(home, 'state.json'), JSON.stringify({ ais: {}, paths: null, order: [], paused: false, apps: [app('night', 'Night watch'), app('recipes', 'Recipe box'), app('garden', 'Garden planner'), app('desk', 'Draft desk'), app('trips', 'Trip notes')] }))

const browser = await chromium.launch(process.env.BROWSER ? { executablePath: process.env.BROWSER } : { channel: 'chrome' }), wrong = []
let failed
try {
  let going = [], ended = []
  const begin = async more => {
    const context = await browser.newContext({ viewport: { width: 1180, height: 800 }, locale: 'en-US', ...more }), page = await context.newPage()
    context.setDefaultTimeout(15000)
    page.on('pageerror', e => wrong.push(e.message))
    await page.route('**/ui/state*', async route => {
      try {
        const got = await route.fetch({ timeout: 0 }), s = await got.json()
        if (s.ai) {
          for (const a of s.ai) Object.assign(a, { looked: true, looking: false, ready: false, state: { ...a.state, found: false }, setup: null })
          for (const [id, model] of [['claude', 'Opus 5.6'], ['codex', 'GPT-5.5'], ['ollama', 'gemma-small']]) {
            const a = s.ai.find(a => a.id === id)
            Object.assign(a, { ready: true, model, state: { ...a.state, found: true, signedIn: true, trouble: null, models: [{ id: model, name: model, usual: true }] } })
          }
          Object.assign(s, { going: going.map(g => ({ did: [], at: new Date().toISOString(), title: 'What changed since yesterday?', ...g })), ended })
          for (const a of s.apps) if (a.id === 'trips' && page.lost) Object.assign(a, { kind: 'site', site: 'wss://trips.example/owl', account: 'sam', line: { on: false, trouble: 'site_unreachable' } })
        }
        await route.fulfill({ response: got, json: s })
      } catch { await route.abort().catch(() => {}) }
    })
    return page
  }
  const show = async (page, now, done = []) => { going = now; ended = done; await page.evaluate(async () => { S = await call('GET', '/ui/state?rev=-1'); draw() }) }
  const ask = (app, ai, writing = false) => ({ id: app + ai, app, ai, writing })
  const four = [ask('night', 'claude'), ask('recipes', 'claude', true), ask('garden', 'codex'), ask('trips', 'ollama', true)]
  const shot = async (page, name) => {
    await wait(120)
    const tall = await page.evaluate(() => document.querySelector('.whole').scrollHeight), size = page.viewportSize()
    if (tall > size.height) { await page.setViewportSize({ width: size.width, height: tall }); await wait(200) }
    const wide = await page.evaluate(() => document.documentElement.scrollWidth - innerWidth)
    if (wide > 0) wrong.push(`${name} is ${wide} px too wide`)
    await page.screenshot({ path: join(pictures, name + '.jpg'), type: 'jpeg', quality: 80 })
    await page.setViewportSize(size)
  }

  for (const [kind, more] of [['light', {}], ['dark', { colorScheme: 'dark' }], ['phone', { viewport: { width: 390, height: 844 }, deviceScaleFactor: 2 }], ['still', { reducedMotion: 'reduce' }], ['chinese', { locale: 'zh-TW' }]]) {
    const page = await begin(more)
    going = []
    await page.goto(owl('page').split('\n')[0])
    await page.locator('.hub .thing.app').nth(4).waitFor()
    await wait(900)
    page.lost = true
    await show(page, [])
    await wait(400)
    await shot(page, `31-rest-${kind}`)
    page.lost = false
    // At rest nothing is drawn, and nothing runs.
    assert.equal(await page.evaluate(() => { const c = document.querySelector('.drops'); return c.getContext('2d').getImageData(0, 0, c.width, c.height).data.some(x => x) }), false)
    assert.equal(await page.evaluate(() => frame), 0)
    for (const [name, now] of [['asks', [ask('recipes', 'claude')]], ['answers', [ask('recipes', 'claude', true)]], ['four', four], ['two-ais', [ask('night', 'claude'), ask('night', 'codex', true)]]]) {
      await show(page, [])
      await page.waitForFunction(() => { flows.clear(); return true })
      await show(page, now)
      if (kind !== 'still') await wait(process.env.PRINT_PICTURES ? 4300 : 500)
      await shot(page, `31-${name}-${kind}`)
    }
    // One colour for each app, the same one after the page was opened again, and none is another's.
    const colours = () => page.evaluate(() => S.apps.map(a => a.shade))
    assert.deepEqual(await colours(), [1, 2, 3, 4, 5])
    if (kind === 'light') {
      // The first drop of a question goes from the app to the AI, and the first of an answer comes back.
      const where = () => page.evaluate(() => { const f = flows.get('recipesclaude'), gone = (performance.now() - f.from) / 1000 * speed, s = Math.max(0, Math.min(f.way.whole, f.writing ? f.way.whole - gone : gone)); return spot(f, s)[0] })
      for (const writing of [false, true]) {
        await show(page, [])
        await page.evaluate(() => flows.clear())
        await show(page, [ask('recipes', 'claude', writing)])
        await wait(400)
        const first = await where()
        await wait(2400)
        const then = await where()
        assert.ok(writing ? then > first + 40 : then < first - 40, `${writing ? 'the answer' : 'the question'} went from ${first} to ${then}`)
      }
      // An answer that came in one piece is seen on its way, and then all is quiet.
      await show(page, [])
      await page.evaluate(() => flows.clear())
      await show(page, [ask('garden', 'codex')])
      await show(page, [], ['gardencodex'])
      assert.equal(await page.evaluate(() => [...flows.values()].map(f => f.writing).join()), 'true')
      await page.waitForFunction(() => !flows.size && !frame, null, { timeout: 15000 })
      // One that failed is not shown as an answer.
      await show(page, [ask('garden', 'codex')])
      await show(page, [])
      assert.equal(await page.evaluate(() => flows.size), 0)
      // What it costs: the time for one picture with four questions.
      await show(page, four)
      const cost = await page.evaluate(() => { const t = performance.now(); for (let i = 0; i < 100; i++) paint(performance.now()); return (performance.now() - t) / 100 })
      console.log(`One picture takes ${cost.toFixed(2)} ms.`)
      assert.ok(cost < 8)
    }
    await page.context().close()
  }
  if (process.env.RECORD) {
    // The film: one asks and is answered, then four at once.
    const page = await begin({ recordVideo: { dir: pictures, size: { width: 1180, height: 800 } } }), from = Date.now()
    going = []
    await page.goto(owl('page').split('\n')[0])
    await page.locator('.hub .thing.app').nth(4).waitFor()
    await wait(1200)
    const cut = (Date.now() - from) / 1000 - .4
    await show(page, [ask('recipes', 'claude')]); await wait(5000)
    await show(page, [ask('recipes', 'claude', true)]); await wait(4500)
    await show(page, [], ['recipesclaude']); await wait(4000)
    await show(page, four.map(g => ({ ...g, writing: false }))); await wait(4500)
    await show(page, four); await wait(6000)
    await show(page, [], four.map(g => g.id)); await wait(4500)
    const film = await page.video().path()
    await page.context().close()
    execFileSync('ffmpeg', ['-y', '-loglevel', 'error', '-ss', String(cut), '-i', film, '-an', '-r', '30', '-c:v', 'libx264', '-crf', '24', '-pix_fmt', 'yuv420p', '-movflags', '+faststart', join(pictures, '31-flow.mp4')], { stdio: 'inherit' })
    rmSync(film)
  }
  assert.deepEqual(wrong, [])
  console.log('What goes over the lines is right.')
} catch (e) {
  failed = e
  console.error(e, wrong)
  for (const p of browser.contexts().flatMap(c => c.pages())) await p.screenshot({ path: join(pictures, 'failed-flow.jpg'), type: 'jpeg', quality: 62 }).catch(() => {})
} finally {
  await browser.close()
  try { owl('stop') } catch {}
}
if (process.env.PRINT_PICTURES) for (const f of readdirSync(pictures).filter(f => /^31-|flow/.test(f))) {
  for (const part of readFileSync(join(pictures, f)).toString('base64').match(/.{1,60000}/g)) await new Promise(r => process.stdout.write(`PICTURE ${f} ${part}\n`, r))
}
process.exit(failed ? 1 : 0)
