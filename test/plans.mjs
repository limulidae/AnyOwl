// What the page shows of the plan, the account and the money of every AI, in a real browser. The answers are made up, in each shape that
// internal/ai/tell_test.go reads from the programs and the companies. Pictures go to test/pictures. Run: node test/plans.mjs
import { spawn, execFileSync } from 'node:child_process'
import { mkdirSync, mkdtempSync, readFileSync, readdirSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join, resolve } from 'node:path'
import assert from 'node:assert/strict'
import { chromium } from 'playwright-core'

const root = mkdtempSync(join(tmpdir(), 'AnyOwl-')), pictures = resolve('test/pictures'), win = process.platform === 'win32'
const exe = join(root, win ? 'anyowl.exe' : 'anyowl'), env = { ...process.env, ANYOWL_HOME: join(root, 'home'), ANYOWL_NO_BROWSER: '1', ANYOWL_NO_SAMPLES: '1' }
mkdirSync(pictures, { recursive: true })
execFileSync('go', ['build', '-o', exe, '.'], { stdio: 'inherit' })
const [english, chinese] = ['en', 'zh-TW'].map(l => JSON.parse(readFileSync(`internal/web/page/words/${l}.json`, 'utf8')))
const say = (key, put = {}) => english.page[key].replace(/\{(\w+)\}/g, (_, k) => put[k])
const wait = ms => new Promise(r => setTimeout(r, ms))

const hours = n => new Date(Date.now() + n * 36e5).toISOString(), days = n => hours(24 * n)
const bar = (kind, used, more) => ({ kind, used, resets: '0001-01-01T00:00:00Z', ...more }), money = (kind, amount, unit, more) => ({ kind, amount, in: unit, resets: '0001-01-01T00:00:00Z', ...more })
const kim = { who: 'kim@example.com' }, usd = 'USD'
// By the AI and what is special about the answer: what AnyOwl was told, and the words that have to stand on the page.
const told = [
  ['antigravity', '', { account: kim, plans: [bar('seven_day', .44, { model: 'Gemini Models', resets: days(3) }), bar('five_hour', 0, { model: 'Gemini Models', resets: hours(4) }), bar('seven_day', .5, { model: 'Claude and GPT models', resets: days(6) }), bar('five_hour', 0, { model: 'Claude and GPT models' })] }, [kim.who, 'Gemini Models', 'Claude and GPT models', '1 week', '5 hours', '44%', '50%', say('plan.manage')]],
  ['claude', '', { account: { ...kim, of: 'Garden Ltd', plan: 'Max' }, plans: [bar('five_hour', .18, { resets: hours(3) }), bar('seven_day', .42, { resets: hours(60) }), bar('seven_day', .93, { model: 'Opus', resets: hours(60) })], money: [money('beyond', 12.34, 'EUR', { last: 'month', whole: 50 })] }, ['Garden Ltd', '1 week', 'Opus · 1 week', '93%', '€12.34 of €50.00', say('plan.rest', { name: 'Claude' })]],
  ['claude', '-full', { account: kim, plans: [bar('five_hour', 1, { resets: hours(3) }), bar('seven_day', .42, { resets: hours(60) })] }, ['100%'], [say('ai.used_up'), 'It can answer again']],
  ['codex', '', { account: { ...kim, plan: 'Pro' }, plans: [bar('five_hour', .07, { resets: hours(2) }), bar('seven_day', .31, { resets: days(5) }), bar('month', .25, { part: 50, whole: 200, in: 'credits', resets: days(20) })], money: [money('balance', 12.5, 'credits'), money('resets', 2), money('tokens', 1_240_000_000)] }, ['50 of 200 credits', '12.5 credits', '1.24B', say('money.resets')]],
  ['copilot', '', { account: { who: 'kim', of: 'garden', plan: 'Business' }, plans: [bar('month', .4, { name: 'Premium requests', part: 120, whole: 300, resets: days(12) })], money: [money('beyond', 4, 'requests', { last: 'month' })] }, ['Premium requests · 1 month', '120 of 300', '4 requests']],
  ['grok-build', '', { together: true, account: { ...kim, plan: 'Pro' }, plans: [bar('month', .7, { resets: days(22) })], money: [money('beyond', 3.5, usd, { last: 'month', whole: 20 })] }, ['1 month', '70%', '$3.50 of $20.00', say('plan.together', { name: 'Grok' })]],
  ['grok-build', '-kinds', { account: { ...kim, plan: 'Pro' }, plans: [bar('month', .69, { name: 'Grok Models', resets: days(22) }), bar('month', .71, { name: 'Other Models', resets: days(22) })] }, ['Grok Models · 1 month', '71%']],
  ['grok-build', '-silent', { account: kim, silent: true }, [say('plan.silent', { program: 'Grok Build', name: 'Grok' })]],
  ['grok-build', '-asking', { account: kim }, [say('plan.asking', { program: 'Grok Build' })]],
  ['opencode', '', { account: { of: 'Garden', plan: 'Go' }, plans: [bar('five_hour', .1, { name: 'Go', resets: hours(2) }), bar('seven_day', .2, { name: 'Go', resets: days(4) }), bar('month', .3, { name: 'Go', resets: days(17) }), bar('month', .25, { name: 'Budget', part: 10, whole: 40, in: usd, resets: days(17) })] }, ['Go · 5 hours', '$10.00 of $40.00']],
  ['ollama', '', { account: { ...kim, plan: 'Pro' }, plans: [bar('five_hour', .25, { resets: hours(3) }), bar('seven_day', .6, { resets: days(5) })] }, [kim.who, '60%']],
  ['ollama-cloud', '', { plans: [bar('month', .275, { part: 27.5, whole: 100, in: usd, resets: days(15) })], money: [money('balance', 25, usd), money('worth', .5, usd, { last: '30 days' })] }, ['$27.50 of $100.00', '$0.50']],
  ['openrouter', '', { account: { ends: days(200) }, plans: [bar('month', .255, { name: 'API key', part: 25.5, whole: 100, in: usd }), bar('day', .24, { name: 'Free models', part: 12, whole: 50, in: 'requests' })], money: [money('spent', 1.5, usd, { last: 'day' }), money('spent', 4, usd, { last: 'week' }), money('spent', 25.5, usd, { last: 'month' }), money('balance', 74.75, usd)] }, ['$74.75', say('money.spent_week'), 'The key works until', '12 of 50 requests']],
  ['deepseek', '', { money: [money('balance', 110, 'CNY'), money('balance', .002, usd)] }, ['¥110.00', '<$0.01', say('money.balance_in', { unit: 'CNY' })]],
  ['deepseek', '-one', { money: [money('balance', 110, 'CNY'), money('balance', 0, usd)] }, [say('money.balance') + '\n¥110.00']],
  ['vercel', '', { plans: [bar('five_hour', .25, { name: 'Token Pass', part: 1, whole: 4, in: usd, resets: hours(4) })], money: [money('balance', 95.5, usd), money('included', 12.5, usd, { resets: days(9) }), money('spent', 4.5, usd)] }, ['$95.50', say('money.included')]],
  ['venice', '', { money: [money('balance', 50.25, usd), money('included', 100, 'DIEM', { resets: hours(9) })] }, ['100 DIEM']],
  ['huggingface', '', { account: { who: 'kim', plan: 'PRO', ends: days(21) }, mute: true }, ['kim', say('plan.mute_key', { name: 'Hugging Face' }), say('uses.plan_named', { plan: 'PRO' })]],
  ['deepinfra', '', { silent: true }, [say('plan.silent_key', { name: 'DeepInfra' })]],
  ['own', '', { mute: true, name: 'Garden AI' }, [say('plan.mute_own', { name: 'Garden AI' })]],
  ['groq', '', { mute: true }, [say('plan.mute_key', { name: 'Groq' }), say('plan.bills')]],
]

const browser = await chromium.launch(process.env.BROWSER ? { executablePath: process.env.BROWSER } : { channel: 'chrome' })
const run = spawn(exe, ['run'], { env, stdio: 'ignore' }), wrong = []
let failed
try {
  const page = await (await browser.newContext({ viewport: { width: 1180, height: 860 }, locale: 'en-US', reducedMotion: 'reduce' })).newPage()
  page.setDefaultTimeout(15000)
  page.on('pageerror', e => wrong.push(e.message))
  // Every AI is here and signed in, and says what is made up for it. What AnyOwl itself knows of each is left as it is.
  let these = told
  await page.route('**/ui/state*', async route => {
    try {
      const got = await route.fetch({ timeout: 0 }), state = await got.json()
      for (const a of state.ai) {
        const one = these.find(t => t[0] === a.id)
        Object.assign(a, { looked: true, looking: false, ready: !!one, off: false, hasKey: !!one, newer: { state: '' }, account: {}, plans: [], money: [], silent: false })
        a.state = { found: !!one, signedIn: !!one, models: one ? [{ id: 'one', name: 'One', usual: true }] : [], version: one && a.way === 'subscription' ? '2.0.31' : '' }
        a.searches = !!one && a.can.web && !a.search // One that costs extra, or searches with another company, waits for its switch.
        if (one) Object.assign(a, { mute: false, together: false }, one[2])
      }
      await route.fulfill({ response: got, json: state })
    } catch { await route.abort().catch(() => {}) }
  })
  const shot = async name => {
    for (const l of ['', 'zh-']) {
      await page.evaluate(l => speak(l).then(draw), l ? 'zh-TW' : 'en')
      if (l) for (const line of await page.evaluate(() => [...document.querySelectorAll('dialog .plan small, dialog .plan dt')].map(e => e.textContent))) if (/^[A-Z][a-z]+( [a-z]+){2,}/.test(line)) wrong.push(`${name} says in Chinese: ${line}`)
      for (const [kind, width, scheme] of [['desktop', 1180, 'light'], ['phone', 390, 'light'], ['dark', 1180, 'dark']]) {
        await page.setViewportSize({ width, height: 860 })
        await page.emulateMedia({ colorScheme: scheme })
        await wait(100)
        const all = await page.evaluate(() => { const d = document.querySelector('dialog[open]'); return d ? d.scrollHeight + 40 : document.querySelector('.whole').scrollHeight })
        if (all > 860) { await page.setViewportSize({ width, height: all }); await wait(100) }
        const wide = await page.evaluate(() => Math.max(document.documentElement.scrollWidth - innerWidth, ...[...document.querySelectorAll('dialog[open]')].map(d => d.scrollWidth - d.clientWidth)))
        if (wide > 0) wrong.push(`${name} is ${wide} px too wide on ${l}${kind}`)
        await page.screenshot({ path: join(pictures, `${name}-${l}${kind}.jpg`), type: 'jpeg', quality: 70 })
      }
    }
    await page.evaluate(() => speak('en').then(draw))
    await page.setViewportSize({ width: 1180, height: 860 })
    await page.emulateMedia({ colorScheme: 'light' })
  }
  for (let i = 0; ; i++) try { execFileSync(exe, ['page'], { env, stdio: 'pipe' }); break } catch (e) { if (i > 40) throw e; await wait(250) }
  await page.goto(execFileSync(exe, ['page'], { env, encoding: 'utf8' }).split('\n')[0])
  await page.locator('.thing[data-at="ai claude"]').waitFor()
  await shot('40-plans-home')
  // The bars on Home are those on the AI's own page.
  assert.equal(await page.locator('.thing[data-at="ai grok-build"] .meter').count(), 1)
  await page.locator('.thing[data-at="ai openrouter"]').getByText(say('money.left', { n: '$74.75' })).waitFor()
  for (const [id, of, , words, card = [say('ai.ready')]] of told) {
    these = told.filter(t => t[0] !== id || t[1] === of)
    await page.reload()
    const here = page.locator(`.thing[data-at="ai ${id}"]`)
    for (const w of card) await here.getByText(w).waitFor()
    if (card.length > 1) {
      await page.getByRole('heading', { name: say('home.ready', { n: new Set(told.map(t => t[0])).size - 1 }) }).waitFor()
      await shot(`40-plans-home${of}`)
    }
    await here.locator('.open').click()
    const said = await page.locator('dialog .plan').innerText()
    for (const w of words) if (!said.includes(w)) wrong.push(`${id}${of} does not say ${w}: ${said.replaceAll('\n', ' | ')}`)
    if (/undefined|null|NaN|\{|plan\.|money\.|0001/.test(said)) wrong.push(`${id}${of}: ${said}`)
    // What it can do beside writing, and what a search costs before it costs anything.
    const can = await page.locator('dialog .tools').innerText(), needs = { openrouter: ['about $7.00', 'cannot open files'], venice: ['$10.00'], opencode: ['Parallel', 'folders'], antigravity: ['Search the web', 'every command'], groq: [say('can.search_not')], ollama: [say('can.search_not'), 'cannot open files'] }[id] || []
    for (const w of needs) if (!can.includes(w)) wrong.push(`${id}${of} does not say ${w}: ${can.replaceAll('\n', ' | ')}`)
    if (id === 'antigravity') await page.locator('dialog').getByText(say('rules.antigravity')).waitFor()
    if (id !== 'own') assert.match(await page.locator('dialog .plan .own a').getAttribute('href'), /^https:\/\//)
    await shot(`41-plan-${id}${of}`)
  }
  assert.deepEqual(wrong, [])
  console.log(`${told.length} answers are shown whole, on Home and on the AI's own page.`)
} catch (e) { failed = e } finally {
  await browser.close()
  try { execFileSync(exe, ['stop'], { env, stdio: 'ignore' }) } catch { /* It was not running. */ }
  run.kill()
}
if (process.env.PRINT_PICTURES) for (const f of readdirSync(pictures).filter(f => /^4[01]-/.test(f))) {
  for (const part of readFileSync(join(pictures, f)).toString('base64').match(/.{1,60000}/g)) await new Promise(r => process.stdout.write(`PICTURE ${f} ${part}\n`, r))
}
if (failed) console.error(failed, wrong)
process.exit(failed ? 1 : 0)
