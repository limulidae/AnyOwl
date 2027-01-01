// The numbers of the apps on the person's page, in a real browser: what AnyOwl counted, what the page makes of it, and a limit that is
// changed there. The numbers of the past days are made up. Pictures go to test/pictures. Run: node test/usage.mjs
import { spawn, execFileSync } from 'node:child_process'
import { chmodSync, copyFileSync, mkdirSync, mkdtempSync, readdirSync, readFileSync, writeFileSync } from 'node:fs'
import { createHash } from 'node:crypto'
import { tmpdir } from 'node:os'
import { join, resolve } from 'node:path'
import assert from 'node:assert/strict'
import { chromium } from 'playwright-core'

const root = mkdtempSync(join(tmpdir(), 'AnyOwl-')), pictures = resolve('test/pictures'), win = process.platform === 'win32'
const exe = join(root, win ? 'anyowl.exe' : 'anyowl'), programs = join(root, 'programs'), home = join(root, 'home')
const env = { ...process.env, ANYOWL_HOME: home, ANYOWL_NO_BROWSER: '1', ANYOWL_NO_SAMPLES: '1', PATH: programs + (win ? ';' : ':') + process.env.PATH }
for (const d of [programs, home, pictures]) mkdirSync(d, { recursive: true })
execFileSync('go', ['build', '-o', exe, '.'], { stdio: 'inherit' })
execFileSync('go', ['build', '-o', join(root, 'standin.exe'), './test/standin'], { stdio: 'inherit' })
if (!win) { copyFileSync('test/pretend/claude', join(programs, 'claude')); chmodSync(join(programs, 'claude'), 0o755) }
const owl = (...args) => execFileSync(exe, args, { env, encoding: 'utf8' })
const [english, chinese] = ['en', 'zh-TW'].map(l => JSON.parse(readFileSync(`internal/web/page/words/${l}.json`, 'utf8')))
const say = (key, put = {}) => english.page[key].replace(/\{(\w+)\}/g, (_, k) => put[k])
const wait = ms => new Promise(r => setTimeout(r, ms))
const digest = s => createHash('sha256').update(s).digest('hex')

// What was counted by the day before. The days are those of this computer.
const now = new Date(), day = n => { const d = new Date(now.getFullYear(), now.getMonth(), now.getDate() - n, 12); return [d.getFullYear(), d.getMonth() + 1, d.getDate()].map(x => String(x).padStart(2, '0')).join('-') }
const rights = more => ({ commands: 'no', folders: [], most: 100, web: false, ...more })
const token = 'owl_' + 'x'.repeat(43)
const apps = [
  { id: 'recipes', kind: 'site', name: 'Recipe box', site: 'wss://recipes.example/owl', account: 'sam@example.com', secret: 'x', paused: false, rights: rights({ most: 300, tokens: 2_000_000 }), since: new Date(now - 50 * 864e5), used: { day: day(0), count: 61, tokens: 1_712_000 } },
  { id: 'night', kind: 'local', name: 'Night watch', token: digest(token), paused: false, rights: rights({ most: 40 }), since: new Date(now - 50 * 864e5), used: { day: day(0), count: 40, tokens: 90_000 } },
  { id: 'desk', kind: 'local', name: 'Draft desk', token: digest('y'), paused: false, rights: rights(), since: new Date(now - 9 * 864e5), used: { day: day(0), count: 4, tokens: 12_000 } },
]
const who = Object.fromEntries([...apps, { id: 'old', kind: 'site', name: 'Garden planner', site: 'wss://garden.example/owl' }].map(a => [a.id, { name: a.name, same: a.id }]))
const took = [], wave = (n, d) => Math.round(n * (1 + Math.sin(d * 1.9) * .45 + (d % 7 > 4 ? -.35 : 0)))
for (let d = 59; d >= 0; d--) {
  const put = (app, ai, model, count, each, cached = 0, more) => count > 0 && took.push({ day: day(d), app, ai, model, count, in: Math.round(count * each * .8) + cached, cached, out: Math.round(count * each * .2), ...more })
  put('recipes', 'claude', 'claude-opus-5-6', d ? wave(24, d) : 41, 5400, 640_000)
  put('recipes', 'claude', 'claude-haiku-5-5', d ? wave(9, d + 2) : 20, 1900, 90_000)
  put('night', 'claude', 'claude-opus-5-6', d ? wave(12, d + 1) : 22, 2300)
  put('night', 'codex', 'gpt-5.5', d ? wave(9, d + 4) : 18, 3100, 20_000)
  if (d < 9) put('desk', 'ollama', 'gemma-small', d ? wave(6, d) : 4, 2600)
  if (d > 4 && d < 30) put('old', 'claude', 'claude-opus-5-6', wave(7, d), 2100)
}
writeFileSync(join(home, 'state.json'), JSON.stringify({ ais: {}, apps, paths: null, order: [], paused: false, webSeen: true }))
writeFileSync(join(home, 'usage.json'), JSON.stringify({ since: day(59), who, took }))

const browser = await chromium.launch(process.env.BROWSER ? { executablePath: process.env.BROWSER } : { channel: 'chrome' })
const run = [spawn(join(root, 'standin.exe'), ['127.0.0.1:11434', 'What changed today?', '<<say Two files, both about the login.>>'], { stdio: 'inherit', env: { ...process.env, MODELS: 'gemma-small' } })], wrong = []
let failed
try {
  const context = await browser.newContext({ viewport: { width: 1180, height: 860 }, locale: 'en-US', reducedMotion: 'reduce' })
  context.setDefaultTimeout(15000)
  const page = await context.newPage()
  page.on('pageerror', e => wrong.push(e.message))
  let news = {}, gone = false // What there is to say about a newer AnyOwl, and whether nobody answers.
  // The sites are made up, and shown as connected.
  await page.route('**/ui/state*', async route => {
    if (gone) return route.abort()
    try {
      const got = await route.fetch({ timeout: 0 }), state = await got.json()
      for (const a of state.apps ?? []) if (a.line) a.line = { on: true }
      Object.assign(state, news)
      await route.fulfill({ response: got, json: state })
    } catch { await route.abort().catch(() => {}) }
  })
  const shot = async (name, languages = ['', 'zh-']) => {
    await page.mouse.move(2, 400)
    for (const l of languages) {
      await page.evaluate(l => speak(l).then(draw), l ? 'zh-TW' : 'en')
      for (const [kind, width, height, scheme] of [['desktop', 1180, 860, 'light'], ['phone', 390, 844, 'light'], ['dark', 1180, 860, 'dark'], ['narrow', 700, 860, 'light']]) {
        await page.setViewportSize({ width, height })
        await page.emulateMedia({ colorScheme: scheme })
        await wait(150)
        const all = await page.evaluate(() => { const d = document.querySelector('dialog[open]'); return d ? d.scrollHeight + 40 : document.querySelector('.whole').scrollHeight })
        if (all > height) { await page.setViewportSize({ width, height: all }); await wait(120) }
        const wide = await page.evaluate(() => Math.max(document.documentElement.scrollWidth - innerWidth, ...[...document.querySelectorAll('dialog[open], header .in')].map(d => d.scrollWidth - d.clientWidth)))
        if (wide > 0) wrong.push(`${name} is ${wide} px too wide on ${l}${kind}`)
        if (kind !== 'narrow') await page.screenshot({ path: join(pictures, `${name}-${l}${kind}.jpg`), type: 'jpeg', quality: 70 })
      }
    }
    await page.evaluate(() => speak('en').then(draw))
    await page.setViewportSize({ width: 1180, height: 860 })
    await page.emulateMedia({ colorScheme: 'light' })
  }
  const heading = name => page.locator('main').getByRole('heading', { level: 1, name, exact: true }).waitFor()
  const press = name => page.getByRole('button', { name, exact: true }).click()
  const dialog = page.locator('dialog'), close = () => page.locator('dialog .shut').click()
  const row = name => page.locator('.takes .row', { hasText: name })
  const sum = (f, of) => took.filter(f).reduce((n, x) => n + of(x), 0)
  const fresh = x => x.in - x.cached + x.out, week = x => x.day >= day(6)

  await page.goto(owl('page').split('\n')[0])
  await page.locator('nav').getByRole('button', { name: say('usage') }).click()
  await heading(say('usage.most', { app: 'Recipe box' }))
  // Questions are added up over all AIs, and tokens never.
  assert.equal(await page.locator('.tile').first().locator('strong').textContent(), say('usage.questions', { n: sum(week, x => x.count).toLocaleString('en') }))
  assert.equal(await page.locator('.tile').count(), 4)
  await row('Night watch').getByText(say('usage.full')).waitFor()
  await shot('29-usage')
  await page.locator('.tile', { hasText: 'Claude' }).click()
  await heading(say('usage.most_of', { app: 'Recipe box', ai: 'Claude Code' }))
  const [some, all] = [sum(x => week(x) && x.ai === 'claude' && x.app === 'recipes', fresh), sum(x => week(x) && x.ai === 'claude', fresh)]
  await row('Recipe box').getByText(say('usage.part_tokens', { part: Math.round(100 * some / all) + '%', ai: 'Claude Code' })).waitFor()
  await shot('29-usage-one-ai')
  await page.locator('.tile').first().click()
  await press(say('usage.days', { n: 30 }))
  await row('Garden planner').getByText(say('usage.gone'), { exact: true }).waitFor()
  await shot('29-usage-month')

  // One app: its days, its AIs, and its limits, which hold as soon as they are changed.
  await row('Recipe box').locator('.take').click()
  await dialog.getByText('Haiku').waitFor()
  await dialog.locator('.days button').nth(12).click()
  await shot('29-usage-app-month')
  await close()
  await press(say('usage.days', { n: 7 }))
  await row('Night watch').locator('.take').click()
  await shot('29-usage-app')
  await dialog.getByLabel(say('limit.questions')).fill('60')
  await page.getByText(say('saved')).waitFor()
  await dialog.getByText(say('app.today', { n: 40 })).waitFor()
  assert.equal(JSON.parse(readFileSync(join(home, 'state.json'))).apps.find(a => a.id === 'night').rights.most, 60)
  await close()
  await press(say('usage.days', { n: 30 }))
  await row('Garden planner').locator('.take').click()
  await dialog.getByText(say('usage.gone_words')).waitFor()
  assert.equal(await dialog.locator('input').count(), 0)
  await shot('29-usage-app-gone')
  await close()

  // A question that is answered while the page is open is counted at once.
  await press(say('usage.today'))
  const before = Number(await page.locator('.tile').first().locator('b').textContent())
  const base = page.url().split('/#')[0].replace(/\/$/, '')
  const r = await (await fetch(base + '/v1/ask', { method: 'POST', headers: { 'Content-Type': 'application/json', Authorization: 'Bearer ' + token }, body: JSON.stringify({ text: 'What changed today?', ai: 'ollama' }) })).json()
  assert.equal(r.text, 'Two files, both about the login.')
  await page.locator('.tile').first().getByText(String(before + 1), { exact: true }).waitFor()
  await shot('29-usage-today')

  // From an app to its numbers.
  await page.locator('nav').getByRole('button', { name: say('home') }).click()
  await page.locator('.thing', { hasText: 'Draft desk' }).locator('button.open').click()
  await dialog.getByRole('button', { name: say('usage.see') }).click()
  await dialog.getByText(say('usage.limits')).waitFor()
  await close()

  // With one AI there is nothing to choose, and the tokens decide. One that says nothing of tokens is not held for one that took none.
  let change = u => u
  await page.route('**/ui/usage', async route => { if (route.request().method() !== 'GET') return route.fallback(); const got = await route.fetch(); await route.fulfill({ response: got, json: change(await got.json()) }) })
  const as = async f => { change = f; await page.locator('nav').getByRole('button', { name: say('home') }).click(); await page.locator('nav').getByRole('button', { name: say('usage') }).click() }
  await as(u => ({ ...u, since: day(3), took: u.took.filter(x => x.ai === 'claude' && x.day >= day(3)) }))
  await press(say('usage.days', { n: 7 }))
  await heading(say('usage.most_tokens', { app: 'Recipe box' }))
  assert.equal(await page.locator('button.tile').count(), 0)
  await shot('29-usage-single')
  await as(u => ({ ...u, took: u.took.filter(x => x.ai === 'codex' || x.app === 'desk').map(x => x.ai === 'codex' ? { ...x, in: 0, out: 0, cached: 0, untold: x.count } : x) }))
  await row('Night watch').getByText(say('usage.ai_untold', { ai: 'ChatGPT' })).waitFor()
  await shot('29-usage-untold')
  await as(u => ({ ...u, took: [] }))
  await heading(say('usage.none', { n: 7 }))
  await shot('29-usage-none')

  // A newer AnyOwl, step by step. That it really is installed is in test/update.mjs.
  const newer = async (name, renew, card, more) => {
    news = { renew: renew && { version: '0.3.0', new: { en: 'Two AIs can answer the same question, side by side.', 'zh-TW': '\u540c\u4e00\u500b\u554f\u984c\uff0c\u53ef\u4ee5\u8b93\u5169\u500b AI \u4e00\u8d77\u56de\u7b54\u3002' }, way: 'file', done: 0, ...renew }, ...more }
    await page.reload()
    await page.getByText(card).waitFor()
    await shot('30-newer-' + name)
  }
  await newer('here', {}, say('newer.title', { version: '0.3.0' }))
  await newer('apt', { way: 'apt' }, say('newer.apt'))
  await newer('get', { step: 'get', done: 45 }, say('newer.now', { version: '0.3.0' }))
  await newer('put', { step: 'put', way: 'msi', done: 100 }, say('newer.windows'))
  // Between the two versions nobody answers.
  gone = true
  await page.locator('nav').getByRole('button', { name: say('settings') }).click()
  await page.evaluate(() => call('PATCH', '/ui/settings', { noWords: false })) // Something changes, so the page asks again.
  await page.waitForFunction(() => away)
  assert.equal(await page.getByText(say('home.away')).count(), 0)
  await shot('30-newer-between')
  gone = false
  const log = '/home/sam/.anyowl/update.log', no = { way: 'msi', log }
  await newer('no-held', { ...no, code: 'held', by: 'Backup', said: 'Windows Installer 1603' }, say('why.held_by', { app: 'Backup' }))
  await newer('no-admin', { ...no, code: 'admin', said: 'Windows Installer 1602' }, say('why.admin'))
  assert.equal(await page.getByRole('heading', { level: 1 }).count(), 1) // One headline, and it is not that everything works.
  for (const code of ['busy', 'cut', 'failed', 'full', 'held', 'odd', 'offline', 'policy', 'same', 'start']) {
    news = { renew: { ...news.renew, code } }
    await page.reload()
    await page.getByText(say('why.' + code)).waitFor()
    await page.getByText(say('fix.' + code)).waitFor()
  }
  await newer('no-full', { ...no, code: 'full', said: 'Windows Installer 1603' }, say('why.full'))
  await newer('done', null, say('newer.done', { version: '0.3.0' }), { renewed: '0.3.0' })
  // Where the owl beside the clock is. The one there is in test/tray.mjs.
  for (const system of ['windows', 'mac', 'linux']) await newer('owl-' + system, null, say('tray.card_' + system), { owl: true, system })
  await page.getByRole('button', { name: say('tray.seen') }).click()
  await page.getByText(say('tray.card')).waitFor({ state: 'detached' })
  news = { owl: true, system: 'windows' }
  await page.reload()
  await page.locator('nav').getByRole('button', { name: say('settings') }).click()
  await page.getByText(say('tray.show')).waitFor()
  await shot('30-newer-owl-switch')
  news = {}
  await page.reload()
  await page.locator('nav').getByRole('button', { name: say('usage') }).click()
  await heading(say('usage.none', { n: 7 }))

  // Counting begins anew. What an app may still ask does not.
  await as(u => u)
  await press(say('usage.clear'))
  await shot('29-usage-clear')
  await dialog.getByRole('button', { name: say('usage.clear') }).click()
  await heading(say('usage.none', { n: 7 }))
  assert.equal(JSON.parse(readFileSync(join(home, 'usage.json'))).took.length, 0)
  assert.equal(JSON.parse(readFileSync(join(home, 'state.json'))).apps.find(a => a.id === 'night').used.count, 41)
  assert.deepEqual(wrong, [])
  console.log('The numbers on the page are right.')
} catch (e) {
  failed = e
  console.error(e, wrong)
  for (const p of browser.contexts().flatMap(c => c.pages())) await p.screenshot({ path: join(pictures, 'failed-usage.jpg'), type: 'jpeg', quality: 62 }).catch(() => {})
} finally {
  await browser.close()
  try { owl('stop') } catch {}
  for (const p of run) p.kill()
}
if (process.env.PRINT_PICTURES) for (const f of readdirSync(pictures).filter(f => /usage|newer/.test(f))) {
  for (const part of readFileSync(join(pictures, f)).toString('base64').match(/.{1,60000}/g)) await new Promise(r => process.stdout.write(`PICTURE ${f} ${part}\n`, r))
}
process.exit(failed ? 1 : 0)
