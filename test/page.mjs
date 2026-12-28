// The person's page and the demo site, in a real browser, from an empty start to a site that is answered. A stand-in takes the place
// of the AI. Pictures of every step go to test/pictures. Run: npm install --no-save playwright-core && node test/page.mjs
import { spawn, execFileSync } from 'node:child_process'
import { existsSync, mkdirSync, mkdtempSync, readdirSync, readFileSync, rmSync } from 'node:fs'
import { createServer } from 'node:http'
import { homedir, tmpdir } from 'node:os'
import { join, resolve } from 'node:path'
import assert from 'node:assert/strict'
import { chromium } from 'playwright-core'

const root = mkdtempSync(join(tmpdir(), 'AnyOwl-')), pictures = resolve('test/pictures')
const exe = join(root, process.platform === 'win32' ? 'anyowl.exe' : 'anyowl')
const env = { ...process.env, ANYOWL_HOME: join(root, 'home'), ANYOWL_NO_BROWSER: '1' }
const project = process.env.GARDEN || join(process.env.CI ? homedir() : root, 'garden')
mkdirSync(project, { recursive: true })
rmSync(pictures, { recursive: true, force: true })
mkdirSync(pictures, { recursive: true })
execFileSync('go', ['build', '-o', exe, '.'], { stdio: 'inherit' })
execFileSync('go', ['build', '-o', join(root, 'standin.exe'), './cmd/standin'], { stdio: 'inherit' })
const run = [spawn(join(root, 'standin.exe'), ['127.0.0.1:9797',
  'What changed today?', '<<say Two files, both about the login.>>',
  'tea in the afternoon?', '<<say It is warm, it is a reason to stop, and it asks nothing of you. A cup at four is a small wall between the first half of the day and the second.>>',
  'Which seeds', '<<wait 30>> <<say Peas and broad beans, five centimetres deep. Lettuce grows well beside them.>>'], { stdio: 'inherit' })]
const owl = (...args) => execFileSync(exe, args, { env, encoding: 'utf8' })
const [english, chinese] = ['en', 'zh-TW'].map(l => JSON.parse(readFileSync(`internal/web/page/words/${l}.json`, 'utf8')))
const say = (key, put = {}) => english.page[key].replace(/\{(\w+)\}/g, (_, k) => put[k])
const wait = ms => new Promise(r => setTimeout(r, ms))

const browser = await chromium.launch(process.env.BROWSER ? { executablePath: process.env.BROWSER } : { channel: 'chrome' })
const wrong = []
let failed
try {
  const context = await browser.newContext({ viewport: { width: 1180, height: 860 }, locale: 'en-US', reducedMotion: 'reduce' })
  context.setDefaultTimeout(8000)
  const watch = p => { p.on('pageerror', e => wrong.push(e.message)); p.on('console', m => { if (m.type() === 'error' && !/401|403|400/.test(m.text())) wrong.push(m.text()) }) }
  const page = await context.newPage()
  watch(page)
  const at = owl('page').split('\n')[0], base = at.split('/#')[0]

  // A browser that was not let in sees nothing. The page follows the browser's language.
  const stranger = await browser.newContext({ locale: 'zh-TW' })
  const other = await stranger.newPage()
  await other.goto(base)
  await other.getByText(chinese.page['alone.unknown']).waitFor()
  await stranger.close()

  const shot = async (name, p = page) => {
    await wait(350)
    for (const [kind, size, scheme] of [['desktop', { width: 1180, height: 860 }, 'light'], ['phone', { width: 390, height: 844 }, 'light'], ['dark', { width: 1180, height: 860 }, 'dark']]) {
      await p.setViewportSize(size)
      await p.emulateMedia({ colorScheme: scheme })
      await wait(120)
      const wide = await p.evaluate(() => document.documentElement.scrollWidth - innerWidth)
      if (wide > 0) wrong.push(`${name} is ${wide} px too wide on ${kind}`)
      await p.screenshot({ path: join(pictures, `${name}-${kind}.jpg`), type: 'jpeg', quality: 62, fullPage: !(await p.locator('dialog[open]').count()) })
    }
    await p.setViewportSize({ width: 1180, height: 860 })
    await p.emulateMedia({ colorScheme: 'light' })
  }
  const tab = name => page.locator('nav').getByRole('button', { name }).click()

  await page.goto(at)
  await page.getByText(say('first.title')).waitFor()
  assert.equal(new URL(page.url()).hash, '')
  await shot('1-start')

  // An AI: the stand-in, as if it were Ollama.
  await tab('AI')
  await page.getByRole('button', { name: 'Ollama', exact: true }).click()
  await page.getByLabel(say('local.other_address')).fill('http://127.0.0.1:9797/v1')
  await page.getByRole('button', { name: say('local.look') }).click()
  await page.getByText(say('local.found', { name: 'Ollama', n: 2 })).waitFor()
  await page.getByRole('button', { name: 'Done' }).click()
  await page.locator('li.ai', { hasText: 'Ollama' }).locator('.head').click()
  await page.locator('li.ai', { hasText: 'Ollama' }).getByText('Ready').waitFor()
  await page.getByRole('button', { name: say('ai.try') }).click()
  await page.getByText('“Hello from the stand-in.”').waitFor()
  await shot('2-ai')

  // A program on this computer asks, and gets a folder less than it asked for.
  const post = (path, body, token) => fetch(base + path, { method: 'POST', headers: { 'Content-Type': 'application/json', ...(token && { Authorization: 'Bearer ' + token }) }, body: JSON.stringify(body) }).then(r => r.json())
  const link = await post('/v1/connect', { app: 'Night watch', about: 'Reads the changes of a project every evening and writes a short report.', needs: { web: true, folders: [{ path: project }], daily: 40 } })
  const card = page.locator('.ask', { hasText: 'Night watch' })
  await card.getByText(link.check, { exact: true }).waitFor()
  await shot('3-program-asks')
  await card.getByText(say('right.web')).click()
  await card.getByRole('button', { name: say('link.allow'), exact: true }).click()
  await page.getByText(say('link.done', { app: 'Night watch' })).waitFor()
  const { token } = await (await fetch(`${base}/v1/connect/${link.id}?wait=5`)).json()
  assert.ok(token)
  assert.equal((await post('/v1/ask', { text: 'x', web: true }, token)).code, 'not_allowed')
  assert.equal((await post('/v1/ask', { text: 'What changed today?' }, token)).text, 'Two files, both about the login.')

  // The demo site, from its own button.
  const demo = spawn(exe, ['demo'], { env })
  run.push(demo)
  const chatAt = await new Promise(done => demo.stdout.on('data', d => { const m = /http:\/\/[\d.:]+/.exec(d); if (m) done(m[0]) }))
  const chat = await context.newPage()
  watch(chat)
  await chat.goto(chatAt)
  const check = (await chat.locator('#check').textContent({ timeout: 5000 })) || (await wait(1500), await chat.locator('#check').textContent())
  assert.match(check, /^[A-Z2-9]{4}$/)
  await shot('4-site', chat)
  const [asks] = await Promise.all([context.waitForEvent('page'), chat.locator('#open').click()])
  watch(asks)
  await asks.getByText(say('came.words')).waitFor()
  await asks.locator('.ask').getByRole('button', { name: say('next') }).click()
  await asks.locator('.ask', { hasText: 'Small talk' }).getByText(check, { exact: true }).waitFor()
  await shot('5-site-asks', asks)
  await asks.getByRole('button', { name: say('link.allow'), exact: true }).click()
  await asks.getByText(say('link.done', { app: 'Small talk' })).waitFor()
  await asks.close()
  await chat.locator('#who.on').waitFor()
  await chat.locator('#text').fill('What is good about tea in the afternoon?')
  await chat.locator('#send').click()
  await chat.locator('.answer').getByText('and the second.').waitFor()
  await chat.getByText('Ollama · stand-in-small').waitFor()
  await chat.locator('#text').fill('Which seeds go into the ground in March, how deep, how far apart, and what should stand beside them? My garden is small and faces west.')
  await chat.keyboard.press('Enter')
  await chat.locator('.answer.wait').waitFor()
  await tab('Apps')
  await page.getByText(say('state.asking')).waitFor()
  await page.locator('.head', { hasText: 'Night watch' }).click()
  await shot('6-apps')
  await chat.locator('#send').click()
  await chat.getByText('The question was stopped.').waitFor()
  await shot('7-chat', chat)

  await tab('History')
  await page.locator('.head', { hasText: 'What is good about tea' }).click()
  await page.getByText('It is warm').first().waitFor()
  await shot('8-history')

  // Everything pauses, and the site is told.
  await page.getByRole('button', { name: say('pause_all') }).click()
  await chat.getByText('Waiting for your computer').waitFor()
  await page.locator('header').getByRole('button', { name: say('go_on') }).click()

  // The key for a program that speaks OpenAI's format, and the way a missing program is installed.
  await tab('Apps')
  await page.getByRole('button', { name: say('apps.link') }).click()
  await shot('9-link')
  await page.getByLabel('Name', { exact: true }).fill('My editor')
  await page.getByRole('button', { name: say('new.key_make') }).click()
  const key = await page.locator('dialog code', { hasText: 'owl_' }).textContent()
  await page.getByRole('button', { name: 'Done' }).click()
  assert.equal((await post('/openai/v1/chat/completions', { model: 'default', messages: [{ role: 'user', content: 'x' }] }, key)).choices[0].message.content, 'Hello from the stand-in.')
  await tab('AI')
  // A service with an address and a key of the person's own.
  await page.getByRole('button', { name: 'Any other service' }).click()
  await page.getByLabel(say('service.address')).fill('http://127.0.0.1:9797/v1')
  await page.getByLabel('Key', { exact: true }).fill('secret-key')
  await shot('10-key')
  await page.getByRole('button', { name: say('service.save') }).click()
  await page.locator('li.ai', { hasText: 'Any other service' }).getByText('Ready').waitFor()
  const install = page.getByRole('button', { name: /^(Install|Sign in)$/ }).first()
  await install.click()
  await shot('11-install')
  await page.locator('dialog').getByRole('button', { name: 'Close' }).last().click()

  // The other language, on the widest and the narrowest page there is.
  await page.locator('header').getByRole('button', { name: chinese.language }).click()
  await shot('12-ai-zh')
  await tab('Apps')
  await shot('13-apps-zh')

  // The documentation, made as it would be put on the web: on every page nothing is too wide, and nothing goes wrong.
  const site = join(root, 'site')
  execFileSync(process.execPath, ['docs/build.mjs', site], { stdio: 'inherit' })
  const kinds = { html: 'text/html', css: 'text/css', js: 'text/javascript', svg: 'image/svg+xml' }
  const docs = createServer((q, r) => {
    const f = join(site, q.url.split(/[?#]/)[0].replace(/\/$/, '/index.html'))
    if (!existsSync(f)) return r.writeHead(404).end()
    r.writeHead(200, { 'Content-Type': kinds[f.split('.').pop()] ?? 'text/plain' }).end(readFileSync(f))
  })
  await new Promise(go => docs.listen(0, '127.0.0.1', go))
  const read = await context.newPage()
  watch(read)
  for (const name of ['index', 'website', 'program', 'agents', 'reference', 'errors', 'ways', 'use', 'safety']) {
    await read.goto(`http://127.0.0.1:${docs.address().port}/${name}.html`)
    if (name === 'program') {
      await read.getByRole('tab', { name: 'Python' }).first().click()
      assert.equal(await read.locator('[role=tabpanel]:not([hidden])', { hasText: 'import anyowl' }).count(), 1)
    }
    if (['index', 'program', 'ways'].includes(name)) await shot(`20-docs-${name}`, read)
    else for (const width of [1180, 390]) {
      await read.setViewportSize({ width, height: 800 })
      const wide = await read.evaluate(() => document.documentElement.scrollWidth - innerWidth)
      if (wide > 0) wrong.push(`docs ${name} is ${wide} px too wide at ${width}`)
    }
  }
  await read.close()
  docs.close()

  // Unlinking holds at once.
  await page.locator('header').getByRole('button', { name: 'English' }).click()
  if (!(await page.getByRole('button', { name: say('unlink') }).count())) await page.locator('.head', { hasText: 'Night watch' }).click()
  await page.getByRole('button', { name: say('unlink') }).first().click()
  await page.locator('dialog').getByRole('button', { name: say('unlink') }).click()
  await page.locator('.head', { hasText: 'Night watch' }).waitFor({ state: 'detached' })
  assert.equal((await post('/v1/ask', { text: 'x' }, token)).code, 'not_linked')
  assert.deepEqual(wrong, [])
  console.log('The page and the demo site work.')
} catch (e) {
  failed = e
  console.error(e, wrong)
  for (const [i, p] of browser.contexts().flatMap(c => c.pages()).entries()) await p.screenshot({ path: join(pictures, `failed-${i}.jpg`), type: 'jpeg', quality: 62 }).catch(() => {})
} finally {
  await browser.close()
  try { owl('stop') } catch {}
  for (const p of run) p.kill()
}
// For somebody who cannot fetch the pictures any other way: they are written into the log.
if (process.env.PRINT_PICTURES) for (const f of readdirSync(pictures)) await new Promise(r => process.stdout.write(`PICTURE ${f} ${readFileSync(join(pictures, f)).toString('base64')}\n`, r))
process.exit(failed ? 1 : 0)
