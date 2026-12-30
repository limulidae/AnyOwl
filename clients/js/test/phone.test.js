// The part for phones, as far as it goes without a browser: what it leaves at the meeting point, and what it believes. The whole way is
// in test/phone.mjs, and the other end in internal/phone.
import { webcrypto as crypto_ } from 'node:crypto'
import { readFileSync } from 'node:fs'
import { afterEach, test } from 'node:test'
import assert from 'node:assert/strict'
import { connect, readCode } from '../phone.js'

const e = JSON.parse(readFileSync(new URL('../../../spec/phone.json', import.meta.url), 'utf8')), hex = s => Buffer.from(s, 'hex')
const store = first => { let v = first; return { get: async () => v, set: async x => { v = x } } }
const open = async (key, sealed, with_) => {
  const b = Buffer.from(sealed, 'base64url'), k = await crypto_.subtle.importKey('raw', hex(key), 'AES-GCM', false, ['decrypt'])
  return Buffer.from(await crypto_.subtle.decrypt({ name: 'AES-GCM', iv: b.subarray(0, 12), additionalData: Buffer.from(with_) }, k, b.subarray(12))).toString()
}
const real = globalThis.fetch
afterEach(() => { globalThis.fetch = real; delete globalThis.RTCPeerConnection })

// A browser's connection that never comes through.
const peers = kind => {
  const all = []
  globalThis.RTCPeerConnection = class {
    constructor(c) { this.servers = c.iceServers; all.push(this) }
    createDataChannel() { return {} }
    async createOffer() { return { type: 'offer', sdp: 'v=0 the phone' } }
    async setLocalDescription(d) { this.localDescription = d; if (kind) this.onicecandidate({ candidate: { candidate: `candidate:1 1 udp 1 1.2.3.4 5 typ ${kind}` } }); this.onicecandidate({ candidate: null }) }
    async setRemoteDescription() {}
    close() { this.closed = true }
  }
  return all
}
const no = (status, code) => new Response(JSON.stringify({ code }), { status })

test('a code is read as people write it', () => {
  assert.deepEqual(readCode('k7m2p-qrstu').code, e.code)
  assert.deepEqual(readCode(' K7M2P QRSTU ').code, e.code)
  assert.deepEqual(readCode(`https://meet.example/#${e.code}`), { at: 'https://meet.example', code: e.code })
  for (const not of ['', 'K7M2P', 'K7M2PQRSTUV', 'https://meet.example/', 'javascript:alert(1)#K7M2PQRSTU']) assert.equal(readCode(not), null, not)
})

test('the letter is sealed as it is written down, and only for that room', async () => {
  const all = peers('srflx'), sent = []
  globalThis.fetch = async (at, how) => { sent.push([at, how.body]); return no(404, 'computer_off') }
  await assert.rejects(connect({ app: 'Notes', code: `https://meet.example/#${e.code}`, phone: 'Test', keep: store() }), { code: 'code_wrong' })
  const [[at, letter]] = sent, [name, sealed] = letter.split('.')
  assert.equal(at, 'https://meet.example/' + e.room)
  assert.equal(name, e.name)
  assert.deepEqual(JSON.parse(await open(e.toComputer, sealed, `${e.room} ${e.name}`)), { offer: 'v=0 the phone' })
  assert.ok(all[0].closed, 'nothing stays open')
})

test('an answer that the computer did not seal is not believed', async () => {
  peers('srflx')
  for (const body of [e.reply, 'AAAA', '<html>', '']) {
    globalThis.fetch = async () => new Response(body)
    await assert.rejects(connect({ app: 'Notes', code: `https://meet.example/#${e.code}`, phone: 'Test', keep: store() }), { code: 'meeting_off' })
  }
})

test('a computer that forgot the app, one that is off, and none at all', async () => {
  peers('srflx')
  const key = await crypto_.subtle.generateKey({ name: 'AES-GCM', length: 256 }, false, ['encrypt', 'decrypt'])
  const home = { id: 'n', at: 'https://meet.example', computer: 'garden', keys: { name: 'n', room: 'r', to: key, from: key } }
  for (const [answer, code] of [[() => no(410, 'not_linked'), 'not_linked'], [() => no(404, 'computer_off'), 'computer_off'], [() => no(429, 'busy'), 'busy'], [() => { throw new TypeError('network') }, 'meeting_off'], [() => new Response('oh', { status: 502 }), 'meeting_off']]) {
    globalThis.fetch = async () => answer()
    await assert.rejects(connect({ app: 'Notes', keep: store([home]) }), { code })
  }
  await assert.rejects(connect({ app: 'Notes', keep: store() }), { code: 'not_linked' })
  await assert.rejects(connect({}), TypeError)
})
