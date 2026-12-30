// The person's page and the small chat, in a real browser, from a computer without any AI to apps that are answered. A program that plays
// Claude Code and a stand-in for Ollama take the place of the AIs. Pictures of every state go to test/pictures. With RECORD=1 the first
// part is recorded instead, at a pace that a person can follow. Run: npm install --no-save playwright-core && node test/page.mjs
import { spawn, execFileSync } from 'node:child_process'
import { chmodSync, copyFileSync, existsSync, mkdirSync, mkdtempSync, readdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { createServer } from 'node:http'
import net from 'node:net'
import { homedir, tmpdir } from 'node:os'
import { join, resolve } from 'node:path'
import assert from 'node:assert/strict'
import { chromium } from 'playwright-core'

const root = mkdtempSync(join(tmpdir(), 'AnyOwl-')), pictures = resolve('test/pictures'), record = !!process.env.RECORD, win = process.platform === 'win32'
const exe = join(root, win ? 'anyowl.exe' : 'anyowl'), programs = join(root, 'programs')
const env = { ...process.env, ANYOWL_HOME: join(root, 'home'), ANYOWL_NO_BROWSER: '1', PATH: programs + (win ? ';' : ':') + process.env.PATH }
const project = process.env.GARDEN || join(process.env.CI ? homedir() : root, 'garden')
for (const d of [project, programs]) mkdirSync(d, { recursive: true })
rmSync(pictures, { recursive: true, force: true })
mkdirSync(pictures, { recursive: true })
execFileSync('go', ['build', '-o', exe, '.'], { stdio: 'inherit' })
execFileSync('go', ['build', '-o', join(root, 'standin.exe'), './test/standin'], { stdio: 'inherit' })
const run = []
const owl = (...args) => execFileSync(exe, args, { env, encoding: 'utf8' })
const [english, chinese] = ['en', 'zh-TW'].map(l => JSON.parse(readFileSync(`internal/web/page/words/${l}.json`, 'utf8')))
const say = (key, put = {}) => english.page[key].replace(/\{(\w+)\}/g, (_, k) => put[k])
// What the program that plays Claude Code says is in files beside it.
const install = () => { copyFileSync('test/pretend/claude', join(programs, 'claude')); chmodSync(join(programs, 'claude'), 0o755) }
const pretend = (name, words) => words === undefined ? rmSync(join(programs, name), { force: true }) : writeFileSync(join(programs, name), words)
const wait = ms => new Promise(r => setTimeout(r, ms))
const beat = (ms = 1100) => record ? wait(ms) : null

const browser = await chromium.launch(process.env.BROWSER ? { executablePath: process.env.BROWSER } : { channel: 'chrome' })
const wrong = []
let failed
try {
  const context = await browser.newContext({ viewport: { width: 1180, height: 860 }, locale: 'en-US', ...record ? { recordVideo: { dir: pictures, size: { width: 1180, height: 860 } } } : { reducedMotion: 'reduce' } })
  context.setDefaultTimeout(15000)
  const watch = p => { p.on('pageerror', e => wrong.push(e.message)); p.on('console', m => { if (m.type() === 'error' && !/401|403|400|ERR_CONNECTION/.test(m.text())) wrong.push(`${m.text()} ${m.location().url}`) }) }
  const began = [], open_ = p => { began.push([p, Date.now()]); return p }
  if (!win) { pretend('slow', record ? '1800' : '6000'); install() }
  const page = open_(await context.newPage())
  watch(page)
  const at = owl('page').split('\n')[0], base = at.split('/#')[0]

  // A browser that was not let in sees nothing. The page follows the browser's language.
  if (!record) {
    const stranger = await browser.newContext({ locale: 'zh-TW' })
    const other = await stranger.newPage()
    await other.goto(base)
    await other.getByText(chinese.page['alone.unknown']).waitFor()
    await stranger.close()
  }

  let chat_ = null, site_ = null
  // foreign is what a page in Chinese says in English though there is Chinese for it. Names, and what apps and AIs say, are not among the words.
  const foreign = ([en, zh]) => {
    const own = Object.keys(en).filter(k => zh[k] !== en[k] && /[a-z]/.test(en[k].replace(/\{\w+\}/g, ''))).map(k => new RegExp('^' + en[k].replace(/[.*+?^$()|[\]\\]/g, '\\$&').replace(/\{\w+\}/g, '.+') + '$'))
    const out = [], walk = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT)
    while (walk.nextNode()) { const said = walk.currentNode.data.trim(); if (said && own.some(o => o.test(said))) out.push(said) }
    return out
  }
  // A picture of the page is taken in both languages, unless what it shows is over by then.
  const shot = async (name, p = page, quick) => {
    if (record) return wait(1400)
    await wait(350)
    await p.mouse.move(2, 400)
    await wait(500) // A yes can be pressed only after it could be read.
    for (const l of p === chat_ || p === site_ || quick ? [''] : ['', 'zh-']) {
    if (l) {
      await p.evaluate(() => speak('zh-TW').then(draw))
      for (const one of await p.evaluate(foreign, [english.page, chinese.page])) wrong.push(`${name} says in Chinese: ${one}`)
    }
    for (const [kind, size, scheme] of [['desktop', { width: 1180, height: 860 }, 'light'], ['phone', { width: 390, height: 844 }, 'light'], ['dark', { width: 1180, height: 860 }, 'dark']]) {
      await p.setViewportSize(size)
      await p.emulateMedia({ colorScheme: scheme })
      await wait(120)
      const all = await p.evaluate(() => document.querySelector('dialog[open]') ? 0 : (document.querySelector('.whole') ?? document.documentElement).scrollHeight)
      // A Mac with an Apple chip draws nothing that is higher than 16384.
      if (all > size.height) { await p.setViewportSize({ width: size.width, height: Math.min(all, 16_000) }); await wait(120) }
      const wide = await p.evaluate(() => document.documentElement.scrollWidth - innerWidth)
      if (wide > 0) wrong.push(`${name} is ${wide} px too wide on ${kind}`)
      await p.screenshot({ path: join(pictures, `${name}-${l}${kind}.jpg`), type: 'jpeg', quality: 62 })
    }
    if (l) await p.evaluate(() => speak('en').then(draw))
    }
    await p.setViewportSize({ width: 1180, height: 860 })
    await p.emulateMedia({ colorScheme: 'light' })
  }
  const tab = name => page.locator('nav').getByRole('button', { name }).click()
  const card = (name, p = page) => p.locator('.thing', { hasText: name })
  const press = (name, p = page) => p.getByRole('button', { name, exact: true }).click()

  // A computer with no AI. What is installed or started while the page is open appears on it by itself.
  await page.goto(at)
  if (!win) {
    await page.getByRole('heading', { name: say('home.looking') }).waitFor()
    if (record) await page.getByRole('heading', { name: say('home.found', { name: 'Claude' }) }).waitFor()
    else {
      await page.screenshot({ path: join(pictures, '00-looking-desktop.jpg'), type: 'jpeg', quality: 62 })
      pretend('claude')
    }
    pretend('slow')
  }
  if (!record) {
    await page.getByRole('heading', { name: say('home.none') }).waitFor()
    assert.equal(new URL(page.url()).hash, '')
    await shot('01-nothing')
  }
  await beat(3000)
  run.push(spawn(join(root, 'standin.exe'), ['127.0.0.1:11434',
    'What changed today?', '<<say Two files, both about the login.>>',
    'tea in the afternoon?', '<<say It is warm, it is a reason to stop, and it asks nothing of you. A cup at four is a small wall between the first half of the day and the second.>>',
    'Which seeds', '<<wait 30>> <<say Peas and broad beans, five centimetres deep. Lettuce grows well beside them.>>'], { stdio: 'inherit', env: { ...process.env, MODELS: 'gemma-small,gemma-large' } }))
  await page.getByRole('heading', { name: say('home.found', { name: 'Ollama' }) }).waitFor()
  await card('Ollama').getByText(say('ai.ready')).waitFor()
  await shot('02-found')
  if (!win) {
    if (!record) install()
    await card('Claude').getByText(say('plan.used', { n: 18 })).waitFor({ timeout: 40000 }) // The program that plays Claude is asked twice, and is slow.
    await page.getByRole('heading', { name: say('home.ready', { n: 2 }) }).waitFor()
  }
  await beat()
  await shot('03-ready')
  const first = win ? 'Ollama' : 'Claude'
  // A card says how its AI is, and has a button only when there is something to do. The frame that shows where the keyboard is goes round
  // the whole card, and covers none of its rows.
  const dialog = page.locator('dialog'), close = () => page.locator('dialog .shut').click()
  assert.equal(await page.locator('.ais .thing').getByRole('button', { name: say('ai.try'), exact: true }).count(), 0)
  if (!record) {
    const wide = page.viewportSize()
    for (const width of [1280, 700, 360]) {
      await page.setViewportSize({ width, height: wide.height })
      await card(first).locator('.open').focus()
      await page.keyboard.press('Shift+Tab')
      await page.keyboard.press('Tab')
      const over = await card(first).evaluate(c => {
        const head = c.querySelector('.open'), s = getComputedStyle(head), round = getComputedStyle(c), end = head.getBoundingClientRect().bottom + (s.outlineStyle === 'none' ? 0 : parseFloat(s.outlineWidth) + parseFloat(s.outlineOffset))
        return { at: document.activeElement === head, round: round.outlineStyle, covered: [...c.children].filter(x => x !== head && x.getBoundingClientRect().top < end).map(x => x.className) }
      })
      assert.deepEqual(over, { at: true, round: 'solid', covered: [] }, `at ${width}`)
    }
    await shot('03-focus')
    await page.setViewportSize(wide)
    await page.evaluate(() => document.activeElement.blur())
  }
  await card(first).locator('.open').click()
  await dialog.getByRole('button', { name: say('ai.try') }).click()
  await dialog.getByText(say('ai.trying')).or(dialog.getByText(/^Answered in \d/)).first().waitFor() // A quick one has answered already.
  await dialog.getByText(/^Answered in \d/).waitFor()
  await shot('04-tested')
  await close()

  // Adding an AI: what does the person have already?
  if (!record) {
    await press(say('add.title'))
    await shot('05-add-ai')
    for (const kind of ['plan', 'free', 'key']) {
      await dialog.locator('.way', { hasText: say('add.' + kind) }).click()
      if (kind === 'key') await dialog.getByLabel(say('add.company')).selectOption({ label: 'OpenAI API' })
      await shot('05-add-ai-' + kind)
      if (kind === 'free') {
        await dialog.locator('.way', { hasText: 'LM Studio' }).click()
        await shot('05-add-ai-lm-studio')
        await dialog.getByRole('button', { name: say('back') }).click()
      }
      await dialog.getByRole('button', { name: say('back') }).click()
    }
    await close()
  }

  // Adding an app is waiting for it to ask. What cannot ask has other ways.
  if (!record) {
    await press(say('new.title'))
    await shot('06-add-app')
    await dialog.getByText(say('new.others')).click()
    await shot('06-add-app-others')
    await close()
  }

  // The small chat, with one press and a yes.
  await press(say('demo.try'))
  const wants = page.locator('.ask', { hasText: 'Small talk' })
  await wants.waitFor()
  await shot('07-chat-asks')
  await beat()
  await wants.getByRole('button', { name: say('link.allow'), exact: true }).click()
  await page.locator('.won.on').getByText(say('link.done', { app: 'Small talk' })).waitFor()
  await shot('08-connected')
  await beat(1800)
  const [chat] = await Promise.all([context.waitForEvent('page'), page.locator('.won').getByRole('link', { name: say('demo.open') }).click()])
  watch(chat)
  chat_ = chat
  open_(chat)
  if (record) await chat.setViewportSize({ width: 590, height: 860 })
  await chat.getByRole('heading', { name: 'Connected to your computer' }).waitFor()
  await shot('09-chat', chat)
  const ask = async (p, text) => { await p.locator('#text').fill(text); await p.keyboard.press('Enter'); await p.locator('.answer.wait').last().waitFor() }
  await ask(chat, 'What is good about tea in the afternoon?')
  await chat.locator('.answer:not(.wait)').getByText(first, { exact: false }).waitFor()
  await ask(chat, 'Which seeds go into the ground in March, how deep, how far apart, and what should stand beside them? My garden is small and faces west.')
  await page.getByRole('heading', { name: say('home.asked', { ai: first, app: 'Small talk' }) }).waitFor()
  await shot('10-answering', page, true)
  if (record) await wait(7000)
  else if (await chat.locator('.answer.wait').count()) {
    await card('Small talk').getByRole('button', { name: say('stop') }).click()
    await chat.getByText('The question was stopped.').waitFor()
  }
  await shot('11-chat-answers', chat)
  // The chat that comes with AnyOwl speaks the language of the page that opens it.
  if (!record) {
    const at = await page.evaluate(() => S.apps.find(a => a.open).open), again = await context.newPage()
    await again.goto(at + '&lang=zh-TW')
    await again.getByRole('heading', { name: chinese.page['chat.hello'] }).waitFor()
    assert.equal(await again.title(), chinese.page['demo.name'])
    chat_ = again
    await shot('09-chat-zh', again)
    await ask(again, 'What is good about tea in the afternoon?')
    await again.locator('.answer:not(.wait)').getByText(first, { exact: false }).waitFor()
    await shot('11-chat-answers-zh', again)
    for (const one of await again.evaluate(foreign, [english.page, chinese.page])) wrong.push('the chat says in Chinese: ' + one)
    await again.goto(at + '&lang=en')
    await again.close()
    chat_ = chat
    // Taken out and connected again while the chat is open: it goes on by itself, and so does one that AnyOwl has forgotten.
    await card('Small talk').locator('button.open').click()
    await dialog.getByRole('button', { name: say('remove') }).click()
    await dialog.getByRole('button', { name: say('remove') }).click()
    await chat.locator('#check').getByText(/^[A-Z2-9]{4}$/).waitFor()
    await press(say('demo.try'))
    await wants.getByRole('button', { name: say('link.allow'), exact: true }).click()
    await page.locator('.won').getByRole('button', { name: say('done') }).click()
    await chat.getByRole('heading', { name: 'Connected to your computer' }).waitFor()
    for (const n of [1, 2]) {
      await ask(chat, 'What is good about tea in the afternoon?')
      await chat.locator('.answer:not(.wait):not(.bad)').getByText(first, { exact: false }).nth(n - 1).waitFor()
      await chat.evaluate(() => { after = 'c_forgotten' })
    }
  }

  // A program on this computer asks, and gets a folder less than it asked for.
  const post = (path, body, token) => fetch(base + path, { method: 'POST', headers: { 'Content-Type': 'application/json', ...(token && { Authorization: 'Bearer ' + token }) }, body: JSON.stringify(body) }).then(r => r.json())
  const link = await post('/v1/connect', { app: 'Night watch', about: 'Reads the changes of a project every evening and writes a short report.', needs: { web: true, folders: [{ path: project }], daily: 40 } })
  const night = page.locator('.ask', { hasText: 'Night watch' })
  await night.getByText(link.check, { exact: true }).waitFor()
  await shot('12-program-asks')
  if (!record) await night.getByRole('button', { name: say('change') }).click()
  await shot('12-program-asks-change')
  if (!record) await night.getByText(say('right.web'), { exact: true }).click()
  await night.getByRole('button', { name: say('link.allow'), exact: true }).click()
  await page.locator('.won.on').getByText(say('link.done', { app: 'Night watch' })).waitFor()
  await beat()
  await page.locator('.won').getByRole('button', { name: say('done') }).click()
  const { token } = await (await fetch(`${base}/v1/connect/${link.id}?wait=5`)).json()
  assert.ok(token)
  if (!record) assert.equal((await post('/v1/ask', { text: 'Is there frost in the forecast this week?', web: true }, token)).code, 'not_allowed')
  assert.equal((await post('/v1/ask', { text: 'What changed today?', ai: 'ollama' }, token)).text, 'Two files, both about the login.')

  // A website, connected from its own button. Its line goes through a gate that can be shut, as when a site is down for a moment.
  if (!existsSync('examples/chat-site/node_modules')) execFileSync(win ? 'npm.cmd' : 'npm', ['install', '--silent', '--no-fund', '--no-audit'], { cwd: 'examples/chat-site', shell: win })
  run.push(spawn(process.execPath, ['server.js'], { cwd: 'examples/chat-site', stdio: 'inherit', env: { ...process.env, PORT: 7791, NAME: 'Recipe box', OWL_URL: 'http://localhost:7790/owl' } }))
  const through = new Set()
  const gate = () => { const g = net.createServer(a => { const b = net.connect(7791, '127.0.0.1'); for (const [x, y] of [[a, b], [b, a]]) { through.add(x); x.on('error', () => y.destroy()); x.on('close', () => { through.delete(x); y.destroy() }); x.pipe(y) } }); return new Promise(go => g.listen(7790, '127.0.0.1', () => go(g))) }
  let open = await gate()
  const site = open_(await context.newPage())
  watch(site)
  site_ = site
  if (record) await site.setViewportSize({ width: 590, height: 860 })
  for (let i = 0; ; i++) try { await site.goto('http://localhost:7791'); break } catch (e) { if (i > 40) throw e; await wait(250) }
  await site.locator('#check').getByText(/^[A-Z2-9]{4}$/).waitFor()
  const check = await site.locator('#check').textContent()
  await shot('13-site', site)
  const to = new URL(await site.locator('#open').getAttribute('href'))
  assert.equal(to.protocol, 'anyowl:') // What the program does with it: it opens the page there.
  const asks = record ? page : await context.newPage()
  watch(asks)
  await asks.goto(`${base}/connect${to.search.replace('?', '#')}`)
  await asks.getByText(say('came.words')).waitFor()
  await asks.locator('.ask').getByRole('button', { name: say('next') }).click()
  const recipes = asks.locator('.ask', { hasText: 'Recipe box' })
  await recipes.getByText(check, { exact: true }).waitFor()
  await shot('14-site-asks', asks)
  await recipes.getByRole('button', { name: say('link.allow'), exact: true }).click()
  await asks.locator('.won.on').getByText(say('link.done', { app: 'Recipe box' })).waitFor()
  await shot('15-site-connected', asks)
  await site.getByRole('heading', { name: 'Connected to your computer' }).waitFor()
  await asks.locator('.won').getByRole('button', { name: say('done') }).click()
  if (!record) await asks.close()
  await beat()
  open.close()
  for (const c of through) c.destroy()
  await card('Recipe box').getByText(say('state.connecting')).waitFor()
  await site.getByRole('heading', { name: 'Connection lost' }).waitFor()
  await beat(2500)
  await shot('16-lost')
  await shot('17-site-lost', site)
  open = await gate()
  if (await card('Recipe box').getByRole('button', { name: say('state.again') }).count()) await card('Recipe box').getByRole('button', { name: say('state.again') }).click().catch(() => {}) // It may be back by itself already.
  await card('Recipe box').getByText(say('state.connected')).waitFor()
  await beat(2500)
  await shot('18-back')
  await site.getByRole('heading', { name: 'Connection lost' }).waitFor({ state: 'hidden' })
  if (record) {
    await beat(2500)
    // One picture of it all: the page on the left, and the app that is open on the right.
    const files = [], from = began.map(([, at]) => (at - began[0][1]) / 1000)
    for (const [p] of began) files.push(p.video())
    await context.close()
    const paths = await Promise.all(files.map(v => v.path())), side = i => `[${i}:v]crop=590:860:0:0,setpts=PTS+${from[i]}/TB[s${i}]`
    execFileSync('ffmpeg', ['-loglevel', 'error', '-y', ...paths.flatMap(f => ['-i', f]), '-filter_complex',
      `[0:v]pad=1770:860:0:0:color=0xE4E8E5[p];${side(1)};${side(2)};[p][s1]overlay=1180:0:eof_action=pass:enable='gte(t,${from[1]})'[q];[q][s2]overlay=1180:0:eof_action=pass:enable='gte(t,${from[2]})'[o]`,
      '-map', '[o]', '-r', '25', '-c:v', 'libx264', '-crf', '26', '-pix_fmt', 'yuv420p', '-movflags', '+faststart', join(pictures, 'recording.mp4')], { stdio: 'inherit' })
    for (const f of paths) rmSync(f)
    throw null
  }

  // All of it at work, as it is shown in docs/use.md.
  await ask(site, 'Which seeds go into the ground in March, how deep, and how far apart?')
  await card('Recipe box').getByText(say('state.asking')).waitFor()
  await shot('18-working', page, true)
  await card('Recipe box').getByRole('button', { name: say('stop') }).click().catch(() => {}) // It may be answered by now.
  await site.locator('.answer:not(.wait)').waitFor()

  // Everything about one AI and one app is behind its card.
  await card(first).locator('button.open').click()
  await dialog.getByText(say('details')).click()
  await dialog.getByText(say('ai.terms')).waitFor()
  await shot('19-one-ai')
  await close()
  await card('Night watch').locator('button.open').click()
  await dialog.getByText(project).waitFor()
  await shot('20-one-app')
  await close()

  await tab(say('log'))
  await page.locator('.head', { hasText: 'What is good about tea' }).last().click()
  await page.getByText('It is warm').first().waitFor()
  await page.locator('.head', { hasText: say('failed.not_allowed') }).click()
  await page.getByRole('button', { name: say('mend.rights') }).waitFor()
  await shot('21-asked')
  await tab(say('settings'))
  await page.getByText(say('settings.advanced')).click()
  await shot('21-settings')
  await press(say('leave'))
  await page.getByText(say('leave.title')).waitFor()
  await shot('21-leave')
  await press(say('cancel'))
  await tab(say('home'))

  // An AI that is too old or signed out says so, and one press puts it right.
  if (!win) {
    for (const [name, words, state, button, doing] of [['version', '1.0.9', 'ai.old', 'ai.update', 'setup.update'], ['signed-out', 'x', 'ai.signed_out', 'ai.signin', 'setup.signin']]) {
      pretend(name, words)
      install() // What is known of a program is asked again when its file is another.
      await page.reload()
      await card('Claude').getByText(say(state)).waitFor()
      await shot('22-' + name)
      await card('Claude').getByRole('button', { name: say(button), exact: true }).click()
      await card('Claude').getByText(say(doing)).waitFor()
      await shot(`22-${name}-doing`, page, true)
      if (name === 'version') install() // As a new version is another file.
      await card('Claude').getByText(say('ai.ready')).waitFor()
    }
    // One that has no newer version says that, and one that fails too. Nothing goes round and round.
    pretend('version', '1.0.9')
    pretend('stuck', '1')
    install()
    await page.reload()
    await card('Claude').getByRole('button', { name: say('ai.update'), exact: true }).click()
    await card('Claude').getByText(say('setup.same', { name: 'Claude Code' }), { exact: false }).waitFor()
    await shot('22-no-newer')
    pretend('stuck', 'EACCES: permission denied')
    await card('Claude').getByRole('button', { name: say('setup.again'), exact: true }).click()
    await card('Claude').getByText(say('setup.admin')).waitFor()
    await shot('22-permission')
    pretend('stuck')
    pretend('version')
    install()
    await page.reload()
    await card('Claude').getByText(say('ai.ready')).waitFor()
  }

  // Everything pauses, and the site is told.
  await tab(say('home'))
  await page.getByRole('button', { name: say('pause_all') }).click()
  await site.locator('#how', { hasText: 'Paused' }).waitFor()
  await shot('23-paused')
  await shot('23-site-paused', site)
  await page.locator('header').getByRole('button', { name: say('go_on') }).click()

  // The key for a program that speaks OpenAI's format.
  await press(say('new.title'))
  await dialog.getByText(say('new.others')).click()
  await dialog.locator('.way', { hasText: say('new.key') }).click()
  await dialog.getByLabel(say('new.key_name'), { exact: true }).fill('Draft desk')
  await dialog.getByRole('button', { name: say('new.key_make') }).click()
  const key = await dialog.locator('code', { hasText: 'owl_' }).textContent()
  await dialog.getByText(say('key.wait', { name: 'Draft desk' })).waitFor()
  assert.equal((await post('/openai/v1/chat/completions', { model: 'default', messages: [{ role: 'user', content: 'x' }] }, key)).choices.length, 1)
  await dialog.getByText(say('key.works', { name: 'Draft desk' })).waitFor()
  await shot('24-key')
  await dialog.getByRole('button', { name: say('done') }).click()
  // A service with an address and a key of the person's own: it charges for every question, and an app that asks for it says so.
  await press(say('add.title'))
  await dialog.locator('.way', { hasText: say('add.key') }).click()
  await dialog.getByLabel(say('add.company')).selectOption({ label: 'Any other service' })
  await dialog.getByLabel(say('add.name')).fill('Workshop AI')
  await dialog.getByLabel(say('ai.address')).fill('http://127.0.0.1:11434/v1')
  await dialog.getByLabel(say('key'), { exact: true }).fill('secret-key')
  await dialog.getByRole('button', { name: say('add.save'), exact: true }).click()
  await card('Workshop AI').getByText(say('ai.ready')).waitFor()
  await page.getByLabel(say('home.first')).selectOption({ label: 'Workshop AI' })
  await page.waitForFunction(() => document.querySelector('.ais .thing b').textContent === 'Workshop AI')
  const more = await post('/v1/connect', { app: 'Fix it', about: 'Repairs what the tests find.', needs: { folders: [{ path: project, write: true }], commands: 'yes' } })
  await page.locator('.ask', { hasText: 'Fix it' }).getByText(more.check, { exact: true }).waitFor()
  await shot('25-asks-for-much')
  await page.locator('.ask', { hasText: 'Fix it' }).getByRole('button', { name: say('link.no') }).click()
  await shot('26-many')

  // An AI that can only work with every command allowed gets that for itself alone. It is a copy of another one with other abilities.
  await page.route('**/ui/state*', async route => {
    const got = await route.fetch({ timeout: 0 }), state = await got.json(), like = state.ai.find(a => a.id === 'claude')
    state.ai = [...state.ai.filter(a => a.id !== 'opencode'), { ...like, id: 'opencode', name: 'OpenCode', can: { ...like.can, folders: true, commands: ['yes'] }, state: { ...like.state, found: true, signedIn: true } }]
    await route.fulfill({ response: got, json: state })
  })
  await page.reload()
  const one = await post('/v1/connect', { app: 'Fix it', about: 'Repairs what the tests find.', needs: { folders: [{ path: project, write: true }], commands: 'ask', commandsFor: { opencode: 'yes', nobody: 'yes' } } })
  const fix = page.locator('.ask', { hasText: 'Fix it' }), alone = say('gives.for_yes', { ai: 'OpenCode' })
  await fix.getByText(one.check, { exact: true }).waitFor()
  await fix.getByText(alone).waitFor()
  await shot('27-one-ai')
  await fix.getByRole('button', { name: say('change') }).click()
  const row = fix.getByLabel(say('commands.for', { ai: 'OpenCode' }))
  await shot('27-one-ai-change')
  await row.selectOption({ label: say('commands.for_none') })
  assert.equal(await fix.getByText(alone).count(), 0)
  await row.selectOption({ label: say('commands.yes') })
  await fix.getByRole('button', { name: say('link.allow'), exact: true }).click()
  await page.locator('.won').getByRole('button', { name: say('done') }).click()
  const may = await (await fetch(`${base}/v1/connect/${one.id}?wait=5`)).json()
  assert.deepEqual((await (await fetch(base + '/v1/status', { headers: { Authorization: 'Bearer ' + may.token } })).json()).rights.commandsFor, { opencode: 'yes' })
  await page.unrouteAll({ behavior: 'ignoreErrors' })
  await page.reload()

  // The other language, by the list with the globe. It is kept.
  await page.locator('.globe select').selectOption({ label: chinese.language })
  await page.reload()
  await page.getByRole('button', { name: chinese.page['pause_all'] }).waitFor()
  await page.locator('.globe select').selectOption({ label: english.language })

  // The documentation, made as it would be put on the web: on every page nothing is too wide, and nothing goes wrong.
  const made = join(root, 'site')
  execFileSync(process.execPath, ['docs/build.mjs', made], { stdio: 'inherit' })
  const kinds = { html: 'text/html', css: 'text/css', js: 'text/javascript', svg: 'image/svg+xml' }
  const docs = createServer((q, r) => {
    const f = join(made, q.url.split(/[?#]/)[0].replace(/\/$/, '/index.html'))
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
    if (['index', 'program', 'ways'].includes(name)) await shot(`30-docs-${name}`, read, true)
    else for (const width of [1180, 390]) {
      await read.setViewportSize({ width, height: 800 })
      const wide = await read.evaluate(() => document.documentElement.scrollWidth - innerWidth)
      if (wide > 0) wrong.push(`docs ${name} is ${wide} px too wide at ${width}`)
    }
  }
  await read.close()
  docs.close()

  // Unlinking holds at once.
  await card('Night watch').locator('button.open').click()
  await dialog.getByRole('button', { name: say('remove') }).click()
  await shot('27-remove')
  await dialog.getByRole('button', { name: say('remove') }).click()
  await card('Night watch').waitFor({ state: 'detached' })
  assert.equal((await post('/v1/ask', { text: 'x' }, token)).code, 'not_linked')
  // AnyOwl stops while the page is open.
  if (!win) {
    owl('stop')
    await page.getByRole('heading', { name: say('home.away') }).waitFor()
    await shot('28-stopped')
  }
  assert.deepEqual(wrong, [])
  console.log('The page and the small chat work.')
} catch (e) {
  if (e) failed = e
  if (e) console.error(e, wrong)
  if (e) for (const [i, p] of browser.contexts().flatMap(c => c.pages()).entries()) await p.screenshot({ path: join(pictures, `failed-${i}.jpg`), type: 'jpeg', quality: 62 }).catch(() => {})
} finally {
  await browser.close()
  try { owl('stop') } catch {}
  for (const p of run) p.kill()
}
// For somebody who cannot fetch the pictures any other way: they are written into the log.
if (process.env.PRINT_PICTURES) for (const f of readdirSync(pictures)) {
  for (const part of readFileSync(join(pictures, f)).toString('base64').match(/.{1,60000}/g)) await new Promise(r => process.stdout.write(`PICTURE ${f} ${part}\n`, r))
}
process.exit(failed ? 1 : 0)
