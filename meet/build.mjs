// Puts the page that Cloudflare serves together: node meet/build.mjs
import { cpSync, mkdirSync, rmSync } from 'node:fs'
import { join } from 'node:path'

const root = join(import.meta.dirname, '..'), out = join(root, 'dist/meet')
rmSync(out, { recursive: true, force: true })
mkdirSync(join(out, 'anyowl'), { recursive: true })
cpSync(join(root, 'meet/page'), out, { recursive: true })
cpSync(join(root, 'internal/web/page/icon.svg'), join(out, 'icon.svg'))
for (const f of ['phone.js', 'answer.js']) cpSync(join(root, 'clients/js', f), join(out, 'anyowl', f))
