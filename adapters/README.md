# Adapters

An adapter teaches ai-porter one AI. It is one JSON file and no code: `<ai>/v<number>.json`. Nothing else in ai-porter knows any AI by name, so adding one means adding one file.

## Only by the front door

An adapter uses what the AI's owner offers and documents for use from other programs, and nothing else:

- **A program** (`"way": "subscription"`): the owner's own command line, unchanged, started the way its documentation says, with the sign-in the person made in it.
- **An API** (`"way": "key"`): the owner's documented API, with a key the person made.
- **On the person's own computer** (`"way": "local"`): the documented address of a program that runs open models.

An adapter never reads a login, a token or a cookie, never speaks a protocol that its owner has not documented, and never pretends to be another program. `official` names the page where the owner documents this way in. `terms` says in one line what the owner's rules mean for its use through another program, where that stands, and the day you read it. When the rules are unclear, `"clear": false`, and the line says what is unclear: the person sees it before they use it.

Do not add an adapter without having read both pages. When the rules forbid or discourage what an adapter does, there is no adapter: `"clear": false` is for silence and for words that can be read two ways. A program that is used with an API key is no `subscription`; add the API.

## Versions

Programs change. An adapter says which versions of its program it is for:

```json
"program": {
  "names": ["claude"],
  "version": ["--version"],
  "from": "2.1.248",
  "before": "3.0",
  "tested": ["2.1.358"],
  "check": [{ "run": ["--help"], "has": ["--restricted", "--tools"] }]
}
```

- The version is asked before every question, from the very program that is about to run.
- A version in `tested` runs. A newer one inside the range runs only after `check` passes: what the program says of itself, without asking its company, must still have everything the adapter leans on. Anything else does not run, and the person is told.
- When a new version of a program needs other arguments, add `v2.json` beside `v1.json` with the new range. The old one stays, for those who have not updated.
- Fixing a mistake in an adapter that was released is a new number too, with the same range: the highest number that fits is taken.

## An API

Most speak the format OpenAI made. This is a whole adapter:

```json
{
  "ai": "example",
  "adapter": 1,
  "name": "Example API",
  "company": "Example",
  "way": "key",
  "speaks": "openai",
  "official": "https://docs.example.com/api/chat",
  "terms": {
    "says": "API keys are made for use from other programs. You pay Example for each question.",
    "saysZh": "API key 本來就是給其他程式用的。每個問題由你付費給 Example。",
    "url": "https://example.com/terms",
    "clear": true,
    "read": "2026-12-28"
  },
  "tried": "",
  "can": { "images": true, "stream": true, "continue": true },
  "address": "https://api.example.com/v1",
  "keyPage": "https://example.com/keys",
  "count": true
}
```

| | |
| --- | --- |
| `speaks` | `openai`: `{address}/chat/completions` and `{address}/models`. `anthropic`: `{address}/messages` and `{address}/models`. |
| `can.images` | Only when the API takes images as `data:` addresses |
| `offers` | Models to offer when it keeps no list at `/models`; the first is the usual one |
| `count` | It understands `stream_options.include_usage`, and so can say how many tokens an answer took. Leave it out when the API refuses fields it does not know. |
| `most` | The longest answer to ask for, where the API wants a number (`anthropic`) |
| `keyPage` | Where a person makes a key |
| `place` | Instead of `address`, how the address looks where each person has their own; they type it in |

## A program

A program is started for one question, is given the question through its input, and says what happens in lines of JSON. The adapter says how each part is written. `claude/v1.json` uses all of this, `codex/v1.json` most of it; read them along with this page.

### What it must be able to do

- answer one question without a screen, and end
- say what it does in lines of JSON (one object to a line)
- **have its hands tied**: with no folder given, no tool may be left to it that reads, writes or runs anything on the computer. This is what an adapter stands or falls with. A line in the instruction ("do not use tools") does not count; arguments that take the tools away do.

If the last is not possible, there can be no adapter for this program yet.

### Conditions

`args`, `lists` and `files` have parts that are used only when their `if` holds: words with spaces between, all of which must hold; `!` turns one round.

| | |
| --- | --- |
| `folder`, `write` | it works in a folder; it may change files there |
| `commands` | it may run commands, in one of these ways: `ask` (each waits for the person), `box` (inside the program's own sandbox), `yes` |
| `web`, `images`, `model`, `effort`, `schema` | the question asks for it |
| `instruction`, `long` | there is one; it is longer than fits in an argument |
| `keep`, `continue` | the conversation is kept; it goes on from an earlier one |
| `windows`, `mac` | the system |

### Values

`{{name}}` in `args`, `files`, `input` and `reply` is replaced. A text that is nothing but `{{name}}` becomes the value itself, so an app's words can never add to the JSON around them.

`{{text}}`, `{{instruction}}`, `{{instructionToml}}`, `{{model}}`, `{{effort}}`, `{{session}}`, `{{folder}}`, `{{images}}`, `{{shut}}` (folders the sandbox must never show), `{{closing}}` (a last line that says the text above is a person's words), `{{file_<name>}}` (where a file from `files` was written), `{{<list>}}` (a list from `lists`, with commas), `{{extra}}` (arguments the person set), `{{switches}}`.

### The parts

| | |
| --- | --- |
| `can` | What it can do: `stream`, `images`, `web`, `continue`, `folders`, `commands` (which of `ask`, `box`, `yes` it can be held to). What is not said here is refused, never left out in silence. `{}` is an adapter for answers in words. |
| `program.names` | What it is called. `scripts`: where npm puts it on Windows. |
| `program.box` | By system, what its sandbox needs: `needs` (programs), `try` (a command that works only where the system lets the sandbox work). `reads`: commands in it can still read everything the person can, and the person is told so. A system not named has no sandbox. |
| `signIn` | What a person types to sign in |
| `signedIn` | How it says whether somebody is: `run`, and `has` (words) or `json` (values). It must not ask the company. A program that cannot say so without asking cannot have an adapter yet. |
| `install` | By system, the owner's own command, from the owner's own https address. Where the owner has none for a system, leave that system out. |
| `own` | For a program that adds files of the person's to every question though it is told not to: `env` (the variable that names its folder), `usual` (where that is, under the person's), `adds` (those files). Where one of them is there, the program gets a folder of its own under ai-porter's, and the person signs in there once more. `skills` and `sign`: where texts are kept that a question calls by name (`$name`), so that no app can call them. |
| `lists` | Lists with conditions. `tools` is special: a program that names its tools at the start is ended when it has one that is not in it. |
| `files` | Files written for one question, readable by nobody else |
| `args` | The arguments |
| `input` | `text`, or `lines` of JSON. `image`: how one image is written where `{{images}}` stands. `open`: the input stays open, for a program that asks. |
| `switches` | For a program that lists its own features (`list`): those to turn off (`off`), those that must be there to be turned off (`must`), and the argument that does it (`flag`) |
| `env` | Set for the program with every question; `{{…}}` works here too. Not set for `check`, `signedIn` and `models`. |
| `models` | How it lists its models without asking one: `args`, `say`, `when`, `each`, `id`, `title` |
| `kinds` | Its tools, by what they do: `read`, `file` (changes one), `command`, `web` |
| `reply` | For a program that asks: `yes`, `no`, `else` (anything else it wants), `stop` |

### Reading what it says

Each rule in `read` has `when` (what the line must look like: a path and its value, one of several values, `"*"` for "is there", `null` for "is not", `{"not": [...]}` for "is there, and none of these"), and `is`, what it means:

| `is` | `get` |
| --- | --- |
| `session` | `id`: its own name for the conversation |
| `model` | `id` |
| `tools` | `list`: the tools it says it has. `name`: some that do not matter. |
| `delta` | `text`: the next words |
| `text` | `text`: a whole answer; the last one counts |
| `tool` | `id`, `name`: it uses a tool. `what`: paths to the words that say on what. |
| `result` | `id`, and `failed` or `code` |
| `ask` | `id`, `name`, `input`: it wants a yes |
| `unknown` | `id`: it wants something ai-porter does not do; answered with `reply.else` |
| `plan` | `kind`, `status`, `used` (0 to 1), `resets` (seconds since 1970): how much of the plan is gone |
| `done` | `text`; `failed` or `ok`; `words`; `in`, `out` (tokens; several paths are added with `+`) |
| `fail` | `words` |

With `each` the rule is for every member of a list, `where` picks among them, and a path that begins with `/` starts at the line again.

A program should be ended by what it does not say in advance, too: a rule for every kind of thing it does, and one with `not` for the kinds that do not exist yet, so that a new version cannot do something unseen.

With no folder given, the program runs in an empty folder that is new for each question; one that goes on with a conversation always runs in the same one.

A program without an argument for instructions gets `{{instruction}}` at the beginning of its `input`. When it does not name its tools at the start, show in the test that it has none.

## Testing one

```
go test ./internal/ai ./adapters
```

checks that every adapter is whole. For a program, the attacks in `internal/ai/cli_test.go` are the real test: they run the program itself against a stand-in for its company, whose answers try everything a stranger's text could make an AI try. Put your program in the table at the top of that file. CI installs it and runs them on Windows, Mac and Linux.

`tried` says how far it got: `""` (nobody has yet), `"stand-in"` (the real program or format, with a stand-in for the company), `"real"` (with a real account; say in the pull request which command you ran: `ai-porter check <ai>` prints a report with nothing private in it).
