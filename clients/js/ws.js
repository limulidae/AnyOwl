// The server's half of a WebSocket (RFC 6455) for Node, as far as it is needed here: no extensions, text both ways.
import { createHash } from 'node:crypto'
import { EventEmitter } from 'node:events'

const most = 32 << 20, before = 4 << 10, pieces = 10_000

export function upgrade(req, socket, head) {
  const key = req.headers['sec-websocket-key']
  if (!/websocket/i.test(req.headers.upgrade || '') || !key || req.headers['sec-websocket-version'] !== '13') {
    socket.end('HTTP/1.1 426 Upgrade Required\r\nUpgrade: websocket\r\nConnection: close\r\n\r\n')
    return null
  }
  const accept = createHash('sha1').update(key + '258EAFA5-E914-47DA-95CA-C5AB0DC85B11').digest('base64')
  socket.write(`HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: ${accept}\r\n\r\n`)
  return new Line(socket, head)
}

class Line extends EventEmitter {
  #socket
  #come = []          // What has arrived and is not read yet,
  #have = 0           // how much that is,
  #need = 2           // and how much has to be there before reading on makes sense.
  #parts = []
  #size = 0
  #open = true
  known = false       // Someone we have not greeted may say little.

  constructor(socket, head) {
    super()
    this.#socket = socket
    socket.setNoDelay(true)
    socket.setTimeout(75_000, () => socket.destroy()) // The owl pings every 25 seconds.
    const take = d => { this.#come.push(d); this.#have += d.length; if (this.#have >= this.#need) this.#read() }
    socket.on('data', take)
    socket.on('error', () => {})
    socket.on('end', () => socket.destroy()) // Node keeps its own half open after an upgrade: the line would seem to be there still.
    socket.on('close', () => { this.#open = false; this.emit('close') })
    if (head.length) queueMicrotask(() => take(head))
  }

  #read() {
    let b = this.#come.length === 1 ? this.#come[0] : Buffer.concat(this.#come)
    const later = need => { this.#come = [b]; this.#have = b.length; this.#need = need }
    for (;;) {
      if (!this.#open) return
      if (b.length < 2) return later(2)
      const last = b[0] & 0x80, kind = b[0] & 0x0f, masked = b[1] & 0x80
      let size = b[1] & 0x7f, at = 2
      if (size === 126) { if (b.length < 4) return later(4); size = b.readUInt16BE(2); at = 4 }
      else if (size === 127) { if (b.length < 10) return later(10); size = Number(b.readBigUInt64BE(2)); at = 10 }
      if (b[0] & 0x70 || !masked) return this.close(1002)
      if (this.#size + size > (this.known ? most : before) || this.#parts.length > pieces) return this.close(1009)
      if (b.length < at + 4 + size) return later(at + 4 + size)
      const mask = b.subarray(at, at + 4), data = Buffer.from(b.subarray(at + 4, at + 4 + size))
      for (let i = 0; i < data.length; i++) data[i] ^= mask[i & 3]
      b = b.subarray(at + 4 + size)
      if (kind === 8) return this.close(1000)
      if (kind === 9) { this.#write(10, data); continue }
      if (kind === 10) continue
      if (size) this.#parts.push(data)
      this.#size += size
      if (!last) continue
      const text = Buffer.concat(this.#parts).toString()
      this.#parts = []
      this.#size = 0
      this.emit('message', text)
    }
  }

  #write(kind, data) {
    if (!this.#open) return
    const n = data.length, head = n < 126 ? Buffer.from([0x80 | kind, n]) : n < 65536 ? Buffer.from([0x80 | kind, 126, n >> 8, n & 255]) : Buffer.alloc(10)
    if (n >= 65536) { head[0] = 0x80 | kind; head[1] = 127; head.writeBigUInt64BE(BigInt(n), 2) }
    this.#socket.write(Buffer.concat([head, data]))
  }

  send(text) { this.#write(1, Buffer.from(text)) }

  close(code = 1000) {
    if (!this.#open) return
    const b = Buffer.alloc(2)
    b.writeUInt16BE(code)
    this.#write(8, b)
    this.#open = false
    this.#socket.end()
    setTimeout(() => this.#socket.destroy(), 2000).unref()
  }
}
