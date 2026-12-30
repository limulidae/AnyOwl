// A website for the test of the page: one line to ask with, and what came of it. Run: PORT=7791 NAME="Recipe box" node test/site/server.js
import { createServer } from 'node:http'
import { readFileSync } from 'node:fs'
import { owlSite } from '../../clients/js/site.js'

const port = process.env.PORT || 7789, app = process.env.NAME || 'Tea house', me = 'you@site'
const owl = owlSite({ app, about: 'Answers questions about tea.', url: process.env.OWL_URL || `http://127.0.0.1:${port}/owl` })
const json = (res, v) => res.writeHead(200, { 'Content-Type': 'application/json' }).end(JSON.stringify(v))
const body = async req => { let s = ''; for await (const part of req) s += part; return JSON.parse(s) }
const api = {
  '/api/me': async (_, res) => { const s = await owl.status(me); json(res, { app, linked: s.linked, on: s.on, paused: s.paused }) },
  '/api/link': async (_, res) => json(res, await owl.link(me)),
  '/api/ask': async (req, res) => {
    res.writeHead(200, { 'Content-Type': 'text/plain; charset=utf-8' })
    try { for await (const words of owl.ai(me).ask((await body(req)).text)) res.write(words) } catch (e) { res.write(e.message) }
    res.end()
  },
}
const page = readFileSync(new URL('index.html', import.meta.url))
const server = createServer((req, res) => {
  if (api[req.url]) return api[req.url](req, res).catch(e => { console.error(e); res.end() })
  if (req.url !== '/') return res.writeHead(404).end()
  res.writeHead(200, { 'Content-Type': 'text/html; charset=utf-8' }).end(page)
})
server.on('upgrade', (req, socket, head) => owl.upgrade(req, socket, head) || socket.destroy())
server.listen(port, '127.0.0.1', () => console.log(`http://127.0.0.1:${port}`))
