import type { Duplex } from 'node:stream'
import type { IncomingMessage } from 'node:http'
import type { About, AI, Needs } from './index.js'
export { OwlError } from './index.js'

export interface Linked { account: string; computer: string; since: number }

/** Where codes and tokens are kept. Only digests of them ever get here. */
export interface Store {
  putCode(digest: string, link: { account: string; name?: string; until: number }): Promise<void>
  /** Gives it and forgets it, in one step: a code is good once. */
  takeCode(digest: string): Promise<{ account: string; name?: string; until: number } | undefined>
  putToken(digest: string, link: Linked): Promise<void>
  getToken(digest: string): Promise<Linked | undefined>
  dropToken(digest: string): Promise<void>
  listTokens(account: string): Promise<(Linked & { digest: string })[]>
}

/** What several servers share, so that a question finds the server that holds the line: Redis' publish and subscribe, for one. */
export interface Bus {
  /** How long the others have to answer, in ms. Usually 300. */
  delay?: number
  publish(channel: string, text: string): unknown
  /** Gives the function that ends it. */
  subscribe(channel: string, f: (text: string) => void): (() => unknown) | Promise<() => unknown>
}

/** What a WebSocket of any library is wrapped as. */
export interface Line {
  send(text: string): void
  close(code?: number): void
  on(event: 'message', f: (text: string) => void): unknown
  on(event: 'close', f: () => void): unknown
}

export interface Site {
  upgrade(req: IncomingMessage, socket: Duplex, head: Buffer): boolean
  accept(line: Line): void
  link(account: string, more?: { name?: string }): Promise<{ code: string; check: string; site: string; open: string; openRunning: string }>
  status(account: string): Promise<{ linked: boolean; on: boolean; ready: boolean; computer?: string; ai: About[]; left: number }>
  ai(account: string): AI
  /** Stops a question by the `id` it was asked with, from anywhere. */
  stop(account: string, id: string): void
  unlink(account: string): Promise<void>
  close(): void
}

export function memoryStore(): Store
export function memoryBus(): Bus
export function owlSite(options: { app: string; url: string; about?: string; needs?: Pick<Needs, 'web' | 'daily'>; store?: Store; bus?: Bus; patience?: number }): Site
