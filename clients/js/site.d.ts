import type { Duplex } from 'node:stream'
import type { IncomingMessage } from 'node:http'
import type { About, AI, Needs } from './index.js'
export { OwlError } from './index.js'

export interface Linked { account: string; computer: string; since: number }

/** Where codes and tokens are stored. The store gets only their digests, never the codes and tokens themselves. */
export interface Store {
  putCode(digest: string, link: { account: string; name?: string; until: number }): Promise<void>
  /** Returns the entry and deletes it, in one step: each code works only once. */
  takeCode(digest: string): Promise<{ account: string; name?: string; until: number } | undefined>
  putToken(digest: string, link: Linked): Promise<void>
  getToken(digest: string): Promise<Linked | undefined>
  dropToken(digest: string): Promise<void>
  listTokens(account: string): Promise<(Linked & { digest: string })[]>
}

/** Connects several servers, so that a question finds the server that has the WebSocket. For example, use Redis publish/subscribe. */
export interface Bus {
  /** How long to wait for the other servers to answer, in ms. The default is 300. */
  delay?: number
  publish(channel: string, text: string): unknown
  /** Returns the function that ends the subscription. */
  subscribe(channel: string, f: (text: string) => void): (() => unknown) | Promise<() => unknown>
}

/** A WebSocket connection. Wrap the WebSocket of any library in this shape. */
export interface Line {
  send(text: string): void
  close(code?: number): void
  on(event: 'message', f: (text: string) => void): unknown
  on(event: 'close', f: () => void): unknown
}

/** One of the person's computers. `id` is only for unlink(): nobody can sign in with it. */
export interface Computer { id: string; name: string; since: number; on: boolean; ready: boolean; paused: boolean }

export interface Site {
  upgrade(req: IncomingMessage, socket: Duplex, head: Buffer): boolean
  accept(line: Line): void
  link(account: string, more?: { name?: string }): Promise<{ code: string; check: string; site: string; open: string; openRunning: string }>
  /** `asking`: AnyOwl is asking the person at this moment. `refused`: they did not allow the connection. A new link() clears this. */
  status(account: string): Promise<{ linked: boolean; on: boolean; ready: boolean; paused: boolean; computer?: string; ai: About[]; left: number; asking: boolean; refused: boolean; computers: Computer[] }>
  ai(account: string): AI
  /** Stops a question by its `id`. You can call it from any request or server. */
  stop(account: string, id: string): void
  /** Disconnects all computers of the account, or only the one with this `id` from status(). */
  unlink(account: string, computer?: string): Promise<void>
  close(): void
}

export function memoryStore(): Store
export function memoryBus(): Bus
export function owlSite(options: { app: string; url: string; about?: string; needs?: Pick<Needs, 'web' | 'daily' | 'choose' | 'ais'>; store?: Store; bus?: Bus; patience?: number }): Site
