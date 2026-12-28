export interface Question {
  text?: string
  id?: string
  system?: string
  schema?: object
  images?: { type: 'image/png' | 'image/jpeg' | 'image/gif' | 'image/webp'; data: string }[]
  web?: boolean
  folder?: string
  write?: boolean
  commands?: boolean
  effort?: 'low' | 'medium' | 'high'
  ai?: string
  model?: string
  minutes?: number
  title?: string
  private?: boolean
  lang?: 'en' | 'zh-TW'
  signal?: AbortSignal
}

export interface Whole {
  type: 'done'
  id: string
  text: string
  json?: unknown
  ai: string
  name: string
  model?: string
  ms: number
  conversation?: string
  did?: { ok: boolean; tool: string; what: string }[]
  used?: { in: number; out: number }
}

export type PorterEvent =
  | { type: 'start'; ai: string; name: string; model?: string }
  | { type: 'text'; text: string }
  | { type: 'doing'; what: string; ok: boolean }
  | { type: 'waiting'; what: string }
  | { type: 'moving'; ai: string; name: string; said?: string }
  | Whole

export class PorterError extends Error {
  code: string
  fix: string
  said: string
}

/** Await it for the whole answer (a text, or the value itself where a schema was given), or loop over it for the words as they come. */
export interface Answer<T = string> extends PromiseLike<T>, AsyncIterable<string> {
  whole: Promise<Whole>
  events(): AsyncIterable<PorterEvent>
  stop(): Promise<unknown>
  catch<R>(no: (e: PorterError) => R): Promise<T | R>
  finally(f: () => void): Promise<T>
}

export interface Talk {
  /** The conversation's name once the first answer is there. Give it to talk({ id }) to go on another day. */
  id?: string
  ask(text: string, more?: Question): Answer
}

export interface AI {
  ask<T = unknown>(text: string, more: Question & { schema: object }): Answer<T>
  ask(text: string, more?: Question): Answer
  ask(question: Question & { text: string }): Answer
  talk(always?: Question): Talk
}

export interface Can { stream?: boolean; images?: boolean; web?: boolean; continue?: boolean; folders?: boolean; commands?: string[] }
export interface About { id: string; name: string; way: 'subscription' | 'key' | 'local'; ready: boolean; can: Can; models: { id: string; name: string }[] }
export interface Needs { web?: boolean; folders?: { path: string; write?: boolean }[]; commands?: 'ask' | 'box' | 'yes'; daily?: number }

export interface Porter extends AI {
  status(): Promise<{ app: string; ready: boolean; paused: boolean; left: number; rights: object; ai: About[] }>
  needs(more: Needs): Promise<void>
  forget(conversation: string): Promise<void>
  stopAll(): Promise<{ stopped: number }>
  unlink(): Promise<void>
}

export function connect(options: {
  /** The name the person sees. */
  app: string
  /** One line on what you use the AI for. */
  about?: string
  needs?: Needs
  /** An ai-porter you bring along, started when none runs. */
  exe?: string
  /** Where the token is kept. Usually a file only this person can read. */
  keep?: { get(): Promise<string | null>; set(token: string | null): Promise<void> }
  /** Show the person the code. Usually it is written to the terminal. */
  onAsk?(asked: { app: string; check: string; open: string; opened: boolean }): void
  signal?: AbortSignal
}): Promise<Porter>

declare const _default: { connect: typeof connect; PorterError: typeof PorterError }
export default _default
