// Sends dist/AnyOwl-<version>.msixbundle to the Microsoft Store as an update of AnyOwl: node pack/windows/store/send.mjs 0.1.0
// Microsoft looks at it before people get it. The first version cannot go this way: the owner hands it in at Partner Center.
//   STORE_TENANT_ID, STORE_CLIENT_ID, STORE_CLIENT_SECRET   an application that Partner Center knows, with the role Manager
// This is the submission API: https://learn.microsoft.com/windows/uwp/monetize/manage-app-submissions
import { readFileSync } from 'node:fs'
import { crc32 } from 'node:zlib'

const version = process.argv[2], name = `AnyOwl-${version}.msixbundle`
const { STORE_TENANT_ID: tenant, STORE_CLIENT_ID: client, STORE_CLIENT_SECRET: secret } = process.env
const signIn = process.env.STORE_SIGN_IN ?? 'https://login.microsoftonline.com', store = process.env.STORE_API ?? 'https://manage.devcenter.microsoft.com' // Others only in the test.
const pause = Number(process.env.STORE_PAUSE ?? 30_000)
const identity = JSON.parse(readFileSync('pack/windows/store/identity.json', 'utf8')).name
if (!identity) throw new Error('pack/windows/store/identity.json is empty: the name has not been reserved in the Store')

const got = async (what, r) => {
  const text = await r.text()
  if (!r.ok) throw new Error(`${what}: ${r.status} ${text.slice(0, 600)}`)
  return text ? JSON.parse(text) : {}
}
const token = (await got('signing in', await fetch(`${signIn}/${tenant}/oauth2/token`, {
  method: 'POST', body: new URLSearchParams({ grant_type: 'client_credentials', client_id: client, client_secret: secret, resource: 'https://manage.devcenter.microsoft.com' }),
}))).access_token
const call = async (method, path, body) => got(`${method} ${path}`, await fetch(`${store}/v1.0/my/${path}`, {
  method, headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' }, body: body ? JSON.stringify(body) : undefined,
}))

const app = (await call('GET', 'applications?top=1000')).value.find(a => a.packageIdentityName === identity)
if (!app) throw new Error(`this account has no app ${identity} in the Store`)
if (!app.lastPublishedApplicationSubmission) throw new Error('the first version has not been published yet. The owner hands it in at Partner Center')
const all = `applications/${app.id}/submissions`
// One that is not finished stands in the way. What we began ourselves, and what never got through, is taken back; what Microsoft looks at is not.
if (app.pendingApplicationSubmission) {
  const at = `${all}/${app.pendingApplicationSubmission.id}`, { status } = await call('GET', at + '/status')
  if (!/^(PendingCommit|Canceled|.*Failed)$/.test(status)) throw new Error(`Microsoft still works on an earlier version (${status}). Run this job again when that is finished`)
  await call('DELETE', at)
}
const next = await call('POST', all)
for (const p of next.applicationPackages) p.fileStatus = 'PendingDelete'
next.applicationPackages.push({ fileName: name, fileStatus: 'PendingUpload', minimumDirectXVersion: 'None', minimumSystemRam: 'None' })
await call('PUT', `${all}/${next.id}`, next)
const up = await fetch(next.fileUploadUrl, { method: 'PUT', headers: { 'x-ms-blob-type': 'BlockBlob' }, body: zip(name, readFileSync('dist/' + name)) })
if (!up.ok) throw new Error(`the upload: ${up.status}`)
await call('POST', `${all}/${next.id}/commit`)
for (let i = 0; ; i++) {
  await new Promise(r => setTimeout(r, pause))
  const { status, statusDetails } = await call('GET', `${all}/${next.id}/status`)
  if (status === 'CommitStarted' && i < 60) continue
  for (const e of [...statusDetails?.errors ?? [], ...statusDetails?.warnings ?? []]) console.log(`${e.code}: ${e.details}`)
  if (status === 'CommitStarted' || /Failed|Canceled/.test(status)) throw new Error(`Microsoft did not take it: ${status}`)
  console.log(`Microsoft has version ${version} and looks at it now (${status}).`)
  break
}

// zip puts one file into an archive as it is: a package is small already.
function zip(name, file) {
  const about = Buffer.alloc(26), end = Buffer.alloc(22), called = Buffer.from(name)
  about.writeUInt16LE(20, 0)
  about.writeUInt16LE(0x21, 8) // The first day that a zip can name.
  about.writeUInt32LE(crc32(file), 10)
  about.writeUInt32LE(file.length, 14)
  about.writeUInt32LE(file.length, 18)
  about.writeUInt16LE(called.length, 22)
  const local = Buffer.concat([Buffer.from('PK\x03\x04'), about, called, file])
  const list = Buffer.concat([Buffer.from('PK\x01\x02'), Buffer.from([20, 0]), about, Buffer.alloc(14), called])
  end.write('PK\x05\x06')
  end.writeUInt16LE(1, 8)
  end.writeUInt16LE(1, 10)
  end.writeUInt32LE(list.length, 12)
  end.writeUInt32LE(local.length, 16)
  return Buffer.concat([local, list, end])
}
