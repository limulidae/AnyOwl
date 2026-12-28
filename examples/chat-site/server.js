// A whole chat site whose answers come from the AI its visitor already has. Run: npm install && npm start
//
// What a site of your own needs of this: porterSite(), the upgrade line, and the four /api calls. Everyone here is one person;
// put your own sign-in in the place of `me`.
import { createServer } from 'node:http'
import { readFile } from 'node:fs/promises'
import { extname } from 'node:path'
import { porterSite } from 'ai-porter/site'

const port = process.env.PORT || 7789
const porter = porterSite({
  app: 'Small talk',
  about: 'A small chat, to show how it is done.',
  url: process.env.PORTER_URL || `http://127.0.0.1:${port}/porter`, // In the open: https://your.site/porter
})
const me = () => 'you@demo'
const going = new Map()

const api = {
  async 'GET /api/me'(req, res) {
    const s = await porter.status(me(req))
    json(res, { linked: s.linked, status: s.on ? s : null })
  },
  async 'POST /api/link'(req, res) {
    const { code, site, openRunning: open } = await porter.link(me(req))
    json(res, { code, site, open })
  },
  async 'POST /api/ask'(req, res) {
    const { id, text, after, lang } = await body(req)
    const answer = porter.ai(me(req)).ask(text, { id, lang, system: 'You are a friendly partner in a small chat. Answer briefly.', ...(after ? { after } : { remember: true }) })
    going.set(id, answer)
    res.on('close', () => { if (going.has(id)) answer.stop() }) // Nobody reads it any more.
    res.writeHead(200, { 'Content-Type': 'application/x-ndjson' })
    try {
      for await (const event of answer.events()) res.write(JSON.stringify(event) + '\n')
    } catch (e) {
      res.write(JSON.stringify({ type: 'error', code: e.code, message: e.message }) + '\n')
    }
    going.delete(id)
    res.end()
  },
  async 'POST /api/stop'(req, res) {
    await going.get((await body(req)).id)?.stop()
    res.writeHead(204).end()
  },
}

const json = (res, v) => res.writeHead(200, { 'Content-Type': 'application/json' }).end(JSON.stringify(v))
const body = async req => { let s = ''; for await (const part of req) if ((s += part).length > 1e6) throw new Error('too long'); return JSON.parse(s) }
const kinds = { '.html': 'text/html', '.css': 'text/css', '.js': 'text/javascript' }

const server = createServer(async (req, res) => {
  try {
    const { pathname } = new URL(req.url, 'http://x')
    if (req.method === 'POST' && !['same-origin', undefined].includes(req.headers['sec-fetch-site'])) return res.writeHead(403).end()
    if (api[`${req.method} ${pathname}`]) return await api[`${req.method} ${pathname}`](req, res)
    const file = pathname === '/' ? '/index.html' : pathname
    if (!/^\/[\w-]+\.\w+$/.test(file)) return res.writeHead(404).end()
    const bytes = await readFile(new URL('public' + file, import.meta.url))
    res.writeHead(200, { 'Content-Type': kinds[extname(file)] + '; charset=utf-8' }).end(bytes)
  } catch (e) {
    if (!res.headersSent) res.writeHead(e.code === 'ENOENT' ? 404 : 400)
    res.end()
  }
})
server.on('upgrade', (req, socket, head) => porter.upgrade(req, socket, head) || socket.destroy())
server.listen(port, '127.0.0.1', () => console.log(`http://127.0.0.1:${port}`))
