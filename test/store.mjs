// Sends a package to a stand-in for Microsoft's Store, which answers as its documentation says: node test/store.mjs
import { cpSync, mkdirSync, mkdtempSync, writeFileSync } from 'node:fs'
import { createServer } from 'node:http'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import assert from 'node:assert/strict'
import { execFileSync, spawn } from 'node:child_process'

const at = mkdtempSync(join(tmpdir(), 'store-'))
mkdirSync(join(at, 'dist')); mkdirSync(join(at, 'pack/windows/store'), { recursive: true })
cpSync('pack/windows/store/send.mjs', join(at, 'pack/windows/store/send.mjs'))
writeFileSync(join(at, 'pack/windows/store/identity.json'), '{"name":"1234.AnyOwl"}')
writeFileSync(join(at, 'dist/AnyOwl-1.2.0.msixbundle'), 'a package')

let did, zip, pending, published, last
const server = createServer(async (q, r) => {
  let body = Buffer.alloc(0)
  for await (const c of q) body = Buffer.concat([body, c])
  const path = q.url.replace('/v1.0/my/', ''), say = (v, code = 200) => r.writeHead(code).end(JSON.stringify(v))
  did.push(`${q.method} ${path}`)
  if (path === '/tenant/oauth2/token') { assert.equal(new URLSearchParams(body.toString()).get('client_secret'), 'word'); return say({ access_token: 'T' }) }
  if (path === '/blob') { assert.equal(q.headers['x-ms-blob-type'], 'BlockBlob'); zip = body; return r.writeHead(201).end() }
  assert.equal(q.headers.authorization, 'Bearer T')
  if (path.startsWith('applications?')) return say({ value: [{ id: '9', packageIdentityName: 'another' }, { id: '7', packageIdentityName: '1234.AnyOwl', lastPublishedApplicationSubmission: published && { id: '1' }, pendingApplicationSubmission: pending && { id: '2' } }] })
  if (path.endsWith('/2/status')) return say({ status: pending })
  if (path.endsWith('/3/status')) return say(did.filter(d => d.endsWith('/3/status')).length < 3 ? { status: 'CommitStarted' } : { status: last, statusDetails: { errors: last === 'CommitFailed' ? [{ code: 'Bad', details: 'why' }] : [], warnings: [] } })
  if (q.method === 'DELETE') return r.writeHead(204).end()
  if (q.method === 'POST' && path.endsWith('/submissions')) return say({ id: '3', fileUploadUrl: `http://127.0.0.1:${server.address().port}/blob`, applicationPackages: [{ fileName: 'old', fileStatus: 'Uploaded' }], listings: { en: 'stays' } }, 201)
  if (q.method === 'PUT') {
    const v = JSON.parse(body)
    assert.deepEqual(v.applicationPackages.map(p => [p.fileName, p.fileStatus]), [['old', 'PendingDelete'], ['AnyOwl-1.2.0.msixbundle', 'PendingUpload']])
    assert.deepEqual(v.listings, { en: 'stays' })
    return say(v)
  }
  if (path.endsWith('/commit')) return say({ status: 'CommitStarted' })
  say({}, 404)
})
await new Promise(r => server.listen(0, '127.0.0.1', r))
const here = `http://127.0.0.1:${server.address().port}`
const send = state => new Promise(done => {
  did = []; ({ pending, published = true, last = 'PreProcessing' } = state)
  const c = spawn(process.execPath, ['pack/windows/store/send.mjs', '1.2.0'], { cwd: at, env: { ...process.env, STORE_TENANT_ID: 'tenant', STORE_CLIENT_ID: 'c', STORE_CLIENT_SECRET: 'word', STORE_SIGN_IN: here, STORE_API: here, STORE_PAUSE: '5' } })
  let said = ''
  c.stdout.on('data', b => said += b); c.stderr.on('data', b => said += b)
  c.on('close', code => { assert.ok(!said.includes('Bearer') && !said.includes('word')); done([code, said]) })
})
let [code, said] = await send({})
assert.equal(code, 0, said); assert.ok(did.includes('POST applications/7/submissions/3/commit'))
writeFileSync(join(at, 'all.zip'), zip)
const python = process.platform === 'win32' ? 'python' : 'python3'
assert.equal(execFileSync(python, ['-c', 'import sys, zipfile; z = zipfile.ZipFile(sys.argv[1]); assert z.testzip() is None; print(z.read("AnyOwl-1.2.0.msixbundle").decode())', join(at, 'all.zip')], { encoding: 'utf8' }).trim(), 'a package')
;[code, said] = await send({ pending: 'PendingCommit' })
assert.equal(code, 0, said); assert.ok(did.includes('DELETE applications/7/submissions/2'))
;[code, said] = await send({ pending: 'Certification' })
assert.notEqual(code, 0); assert.ok(!did.some(d => d.startsWith('DELETE'))); assert.match(said, /still works on an earlier/)
;[code, said] = await send({ published: false })
assert.notEqual(code, 0); assert.match(said, /first version/)
;[code, said] = await send({ last: 'CommitFailed' })
assert.notEqual(code, 0); assert.match(said, /Bad: why/)
server.close()
console.log('ok   what the Store is sent')
