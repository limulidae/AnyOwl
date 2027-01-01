export interface Question {
  text?: string
  id?: string
  system?: string
  schema?: object
  images?: { type: 'image/png' | 'image/jpeg' | 'image/gif' | 'image/webp'; data: string }[]
  web?: boolean
  folder?: string
  write?: boolean
  /** true: as far as the person allowed. A word: no more than that, for this question. */
  commands?: boolean | Commands
  /** The AI may also use the tools that the person connected to it, such as their mail. Needs commands. */
  connected?: boolean
  effort?: 'none' | 'minimal' | 'low' | 'medium' | 'high' | 'xhigh' | 'max' | 'ultra' | 'persistent'
  ai?: string
  /** Only the AI named in `ai` may answer, and with `model` only that model. Otherwise there is an error, and the question is sent to no AI. */
  only?: boolean
  model?: string
  minutes?: number
  title?: string
  private?: boolean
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
  /** What people call the model, for example "Opus 5.6". */
  modelName?: string
  ms: number
  conversation?: string
  did?: { ok: boolean; tool: string; what: string }[]
  /** Pages on the web that the answer rests on, if the AI names them apart from the answer. */
  sources?: { url: string; title?: string }[]
  used?: { in: number; out: number }
}

export type OwlEvent =
  | { type: 'start'; ai: string; name: string; model?: string; modelName?: string }
  | { type: 'text'; text: string }
  | { type: 'doing'; what: string; ok: boolean }
  | { type: 'waiting'; what: string }
  | { type: 'moving'; ai: string; name: string; said?: string }
  | Whole

export class OwlError extends Error {
  code: string
  fix: string
  said: string
}

/** Await it to get the complete answer: a text, or the JSON value if you gave a schema. Or loop over it to get the words as the AI writes them. */
export interface Answer<T = string> extends PromiseLike<T>, AsyncIterable<string> {
  whole: Promise<Whole>
  events(): AsyncIterable<OwlEvent>
  stop(): Promise<unknown>
  catch<R>(no: (e: OwlError) => R): Promise<T | R>
  finally(f: () => void): Promise<T>
}

export interface Talk {
  /** The id of the conversation. It is set after the first answer. To continue the conversation later, use talk({ id }). */
  id?: string
  ask(text: string, more?: Question): Answer
  /** Say that the person began to write. See AI.soon. */
  soon(more?: Question): void
}

export interface AI {
  ask<T = unknown>(text: string, more: Question & { schema: object }): Answer<T>
  ask(text: string, more?: Question): Answer
  ask(question: Question & { text: string }): Answer
  talk(always?: Question): Talk
  /** Say that the person began to write a question, with the same fields that you will ask it with. Leave out the text. The answer then
   *  begins sooner. Nothing is asked or counted, and you can call it on every key. */
  soon(more?: Question): void
}

export interface Can { stream?: boolean; images?: boolean; web?: boolean; continue?: boolean; folders?: boolean; commands?: string[]; connected?: boolean }
export interface About { id: string; name: string; way: 'subscription' | 'key' | 'local'; ready: boolean; can: Can; models: { id: string; name: string }[]; /** This app may choose this AI for a question. */ choose?: boolean; /** Answers when the app names none. */ default?: boolean }
/** ask: the person is asked before each command. box: inside the AI's own sandbox. ask_or_box: an AI that cannot ask uses its sandbox. yes: without asking. */
export type Commands = 'no' | 'ask' | 'ask_or_box' | 'box' | 'yes'
export interface Needs { web?: boolean; folders?: { path: string; write?: boolean }[]; commands?: Commands; /** Instead of commands, for single AIs by their id. */ commandsFor?: Record<string, Commands>; daily?: number; /** Choose the AI and model for each question yourself, with ai and model. */ choose?: boolean; /** The AIs you would like to choose from, by id. */ ais?: string[] }

export interface Owl extends AI {
  status(): Promise<{ app: string; ready: boolean; paused: boolean; left: number; rights: object; ai: About[]; default: { ai: string; model: string } }>
  needs(more: Needs): Promise<void>
  forget(conversation: string): Promise<void>
  stopAll(): Promise<{ stopped: number }>
  unlink(): Promise<void>
}

export function connect(options: {
  /** The name of your app, as the person sees it. */
  app: string
  /** One line that says what you use the AI for. */
  about?: string
  needs?: Needs
  /** The path of an AnyOwl program that you ship with your app. It is started if AnyOwl does not run yet. */
  exe?: string
  /** Where the token is stored. The default is a file that only this person can read. */
  keep?: { get(): Promise<string | null>; set(token: string | null): Promise<void> }
  /** Show the code to the person. The default writes it to the terminal. */
  onAsk?(asked: { app: string; check: string; open: string; opened: boolean }): void
  signal?: AbortSignal
}): Promise<Owl>

declare const _default: { connect: typeof connect; OwlError: typeof OwlError }
export default _default
