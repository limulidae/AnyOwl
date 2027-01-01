# Adapters

An adapter tells AnyOwl how to use one AI. It is one JSON file with no code. No other part of AnyOwl knows any AI by name. To add an AI, you add one file.

## Only official ways

An adapter uses only what the AI's owner offers and documents for use from other programs:

- **A program** (`"way": "subscription"`): the owner's own command line program, unchanged. AnyOwl starts it as its documentation says, with the sign-in that the person made in it.
- **An API** (`"way": "key"`): the owner's documented API, with a key that the person created.
- **On the person's own computer** (`"way": "local"`): the documented address of a program that runs open models.

An adapter never reads a login, a token or a cookie. It never uses a protocol that the owner has not documented. It never pretends to be another program.

`official` is the page where the owner documents this way. `terms` says in one line what the owner's rules mean for use through another program. It also gives the address of those rules and the day you read them. If the rules are unclear, set `"clear": false` and say in that line what is unclear.

Read both pages before you add an adapter. If the rules forbid or discourage what an adapter does, do not add it. `"clear": false` is for rules that say nothing about it, or that can be read in two ways. A program that is used with an API key is not a `subscription`: add the API instead.

Some owners allow questions from other programs, and forbid passing their program on as a bare model for somebody else's agent. Set `"direct": true` for such a program. AnyOwl then does not offer it at the address in OpenAI's format. It also never lets it answer in place of another AI. Say why on the page: `rules.<ai>` in `internal/web/page/words`.

## Files and versions

The name of a file says what it is for:

- `claude/v2.1.325.json` is for Claude Code **2.1.325 and newer**. The number is the version of the program, not of the adapter.
- `openai/api.json` is for an API. An API has no version that you install, so its file has no number.

A new file comes only when a program changes so much that the old file does not fit any more. It begins at that version, and the old file is then for the versions before it. People who have not updated keep the old one.

```json
"program": {
  "names": ["claude"],
  "version": ["--version"],
  "is": "\\(Claude Code\\)",
  "from": "2.1.325",
  "tested": ["2.1.325", "2.1.326"],
  "check": [{ "run": ["--help"], "has": ["--restricted", "--tools"] }]
}
```

- `is` is a pattern for what the program answers to `version`. Another program may have the same name: one that only offers to install the real one, or one of another company. A program that gives another answer, or an error, does not count as this AI. Copy the real answer from the program itself.
- `from` is the first version that passed every test and has every fix that the limits on apps depend on. It is the same number as in the file name; a test checks this.
- `tested` lists the versions that passed every test. For this, the program itself was installed and attacked: see [Testing an adapter](#testing-an-adapter).
- AnyOwl asks for the version before every question. It asks the same program file that it is about to run. A version in `tested` runs.
- A version after `from` that is not in `tested` runs only if `check` passes. `check` reads what the program says about itself, without contacting its company. The page tells the person that this version is very new.
- A version that begins with a higher number than any tested one (3.0 after 2.1) does not run until somebody has tested it. An older version than `from` does not run either. The person sees why, and a button to update.
- To fix a mistake in an adapter, change the file. People get it without a new AnyOwl: see [How a change reaches people](#how-a-change-reaches-people).

## An API

Most APIs use the format that OpenAI made. This is a complete adapter, `example/api.json`:

```json
{
  "ai": "example",
  "name": "Example API",
  "company": "Example",
  "way": "key",
  "speaks": "openai",
  "official": "https://docs.example.com/api/chat",
  "terms": {
    "says": "API keys are made for use from other programs. You pay Example for each question.",
    "url": "https://example.com/terms",
    "clear": true,
    "read": "2026-12-28"
  },
  "can": { "images": true, "stream": true, "continue": true },
  "address": "https://api.example.com/v1",
  "keyPage": "https://example.com/keys",
  "count": true
}
```

| | |
| --- | --- |
| `speaks` | `openai`: `{address}/chat/completions` and `{address}/models`. `anthropic`: `{address}/messages` and `{address}/models`. |
| `can.images` | Only if the API accepts images as `data:` addresses |
| `offers` | The models to offer if the API has no list at `/models`. The first one is the default. |
| `count` | The API supports `stream_options.include_usage`, so it can say how many tokens an answer used. Leave this out if the API refuses fields that it does not know. |
| `most` | The longest answer to ask for, if the API requires a number (`anthropic`) |
| `keyPage` | The page where a person creates a key |
| `is` | Only for a program on this computer whose usual port another program also uses: a pattern for its answer at `{address}/models` |
| `search` | How the API is asked to search the web, if the company runs the search itself. `add`: what is put into the request. `path`: `/responses`, if only that address of the API searches. `sources`: where the pages it found stand in what it sends (`each`, `url`, `title`); not needed for `/responses` and `anthropic`. `costs`: US dollars for 1,000 searches, on top of the answer; the person has to switch such a search on. `about`: `true` if that depends on the model. `url` and `read`: where the company says the price, and the day you read it. Do not write `web` in `can` too. |
| `catalogs` | Only for a program on this computer: its own list of models, if that says more than `/models`. `each`, `id`, `name` and `size` say where things are in the JSON. `kind` says which models answer in words, `inUse` (or `used`, another list) which are loaded. The first list that answers is used |
| `place` | Use this instead of `address` if each person has their own address. It shows what the address looks like, and the person types it in. |

## A program

AnyOwl starts a program for one question. The program gets the question through its input, and reports what happens as lines of JSON. The adapter describes the format of each part. The one for `claude` uses everything on this page, and the one for `codex` uses most of it. Read them together with this page.

### What the program must be able to do

- Answer one question without a screen, and then end.
- Report what it does as lines of JSON (one object per line).
- **Work without tools.** If no folder is given, the program must have no tool that can read, write or run anything on the computer. This is the most important requirement for an adapter. A line in the instruction ("do not use tools") is not enough. There must be arguments that remove the tools.

If the last point is not possible, there can be no adapter for this program yet.

### Conditions

`args`, `lists` and `files` have parts that are used only if their `if` is true. An `if` is one or more words with spaces between them, and all of them must be true. `!` before a word means "not".

| | |
| --- | --- |
| `folder`, `write` | The program works in a folder; it may change files there |
| `commands` | The program may run commands, in one of these ways: `ask` (each command waits for the person), `box` (inside the program's own sandbox), `yes` |
| `web`, `images`, `model`, `effort`, `schema` | The question asks for it |
| `instruction`, `long` | There is an instruction; it is too long for an argument |
| `only` | No other model may see the question. Set this for a program that offers models of several companies: turn off what uses another model, such as helpers and summaries |
| `connected`, `listed` | The question may use connected tools; there is a list of them, at `{{listed}}` |
| `keep`, `continue` | The conversation is kept; it continues an earlier one |
| `windows`, `mac` | The operating system |

### Values

AnyOwl replaces `{{name}}` in `args`, `files`, `input` and `reply`. If a text is only `{{name}}`, it becomes the value itself. So an app's text can never add anything to the JSON around it.

`{{text}}`, `{{instruction}}`, `{{instructionToml}}`, `{{model}}`, `{{effort}}`, `{{session}}`, `{{folder}}`, `{{random}}` and `{{uuid}}` (new for each question, and the same everywhere in it), `{{images}}`, `{{shut}}` (folders that the sandbox must never show), `{{closing}}` (a last line that says that the text above is a person's message), `{{file_<name>}}` (the path of a file from `files`), `{{<list>}}` (a list from `lists`, with commas), `{{keys}}` (the rules made with `keys`, as a list; `{{keysTogether}}` is the same with commas), `{{programToml}}` (the folder of the program itself, as a TOML string), `{{own}}` (the program's own folder, from `own`), `{{scratch}}` (a folder for this question alone, deleted afterwards), `{{apart}}` (a lasting folder of AnyOwl's for this program: for one that would otherwise add the person's own rules and tools to every question), `{{extra}}` (arguments that the person set), `{{switches}}`.

### The parts

| | |
| --- | --- |
| `efforts` | The reasoning efforts this AI itself offers, in its own order, as its program names them (from its `--help` or its owner's documentation — never guessed). The page offers exactly these. Leave it out where the AI has no such setting that AnyOwl knows of. |
| `can` | What the program can do: `stream`, `images`, `web`, `continue`, `folders`, `commands` (which of `no`, `ask`, `box`, `yes` AnyOwl can enforce in a folder; a program that cannot be kept inside the folder has only `yes`), `connected` (the tools that the person connected to the program can be used, and it asks before each use). A request for anything that is not listed here is refused, never silently ignored. `{}` is an adapter for text answers only. |
| `program.names` | The names of the program. `scripts`: where npm puts it on Windows. |
| `program.box` | What the program's sandbox needs on each system: `needs` (programs), `try` (a command that works only if the system lets the sandbox work). `reads`: commands in the sandbox can still read everything that the person can read. The person is told so, and a program that reads files only with commands is then refused where commands are not allowed. A system that is not named has no sandbox. |
| `signIn` | What a person types to sign in |
| `signedIn` | How the program says whether somebody is signed in: `run`, and `has` (words), `not` (words that must be missing) or `json` (values). For a program that is spoken to in lines of JSON: `say` (the lines; a line with an `id` is answered before the next one is sent), `back` (where an answer holds what the next lines need, as `{{back}}`) and `when` (the line to look at). It must never ask a model. AnyOwl does this in the background, so choose the way that contacts the company least. |
| `install` | The owner's own install command for each system, from the owner's own https address. If the owner has none for a system, leave that system out. |
| `account` | How the program says whose plan it uses. See [Plan, account and money](#plan-account-and-money). |
| `manage` | The company's own page on the plan, or on the balance of a key |
| `together` | `true` if the program gives one number for what the company's page shows for each kind of model. The AnyOwl page then says so. |
| `update` | `run` brings the program up to date by itself. `winget` is its id there. `newest` says who knows which version is the newest: `from`, the owner's own address, or `run`, a command of the program that only looks. `at` is where the version stands in the JSON. `channel` reads from the program's settings which versions the person chose to get. For a copy from npm, Homebrew or WinGet, AnyOwl asks there. |
| `own` | For a program that adds the person's own files to every question even when it is told not to: `env` (the variable that names its folder), `usual` (the normal location of that folder, in the person's home folder), `adds` (those files). If one of those files exists, the program gets its own folder inside AnyOwl's folder, and the person signs in there once more. `skills` and `sign`: where the program keeps texts that a question can call by name (`$name`), so that no app can call them. `program`: where a launcher from npm unpacks the program in that folder; AnyOwl then starts the program itself. `takes`: small files that the program makes slowly when its folder is new, and that say nothing about the person; a question that gets a new folder begins with them. |
| `connected` | Where the program keeps the list of tools that the person connected to it: `file` (in the person's home folder, or in the folder that the variable `env` names) and `has` (the name of the list in this file). AnyOwl looks only whether the list is there, and gives the program the path. `tools` is how the names of these tools begin. `called` is a pattern and its replacement, to show such a name to people. |
| `search` | For a program that searches with the service of another company: `service` is its name, and `url` is the owner's page about it. The person has to switch such a search on. Do not write `web` in `can` too. |
| `lists` | Lists with conditions. `tools` is special: if a program names its tools at the start, AnyOwl ends it when it has a tool that is not in this list. |
| `files` | Files that are written for one question. Nobody else can read them. `place` is for a program that looks for a file only in the folder where it works: the file's place in there. It is used only if no folder is given (`"if": "!folder"`). |
| `keys` | How this program is told not to read a file: a rule with `{{key}}` in it. AnyOwl makes one rule for each file name that usually holds a key or a password. A program that works in folders needs this. |
| `args` | The arguments |
| `input` | `text`, or `lines` of JSON. `image`: the format of one image, used in place of `{{images}}`. `open`: the input stays open, for a program that asks for permission. |
| `forget` | For a program that has no argument to keep a conversation out of its own list: how to delete it, in the same form as `signedIn`. `{{session}}` is the name that the program itself gave it. If it gave none, nothing is run. AnyOwl does this after every question that is not kept, also after one that was stopped. Give the conversation a name with `{{random}}` or `{{uuid}}` in `args`, so that the command knows it. |
| `gone` | Needed if `can.continue` is set. A program may delete its own record of a conversation. `says` is a pattern for its words when it no longer has one. `look` is for a program that would quietly begin a new conversation: a command that AnyOwl runs first, and that says these words. The app then gets the error `not_found`. |
| `report` | For a program that does not say in its output how many tokens it used, but can write it to a file. Pass `{{report}}` as the path of the file. `each` is the list in it, `in` and `out` are the numbers in each entry. If the entries also say how much came from the cache, put its path into `cached` of the rule for `done`. |
| `switches` | For a program that lists its own features (`list`): the features to turn off (`off`), the features that must exist so that they can be turned off (`must`), and the argument that turns one off (`flag`) |
| `mentions` | For a program that replaces `@name` in a question with the contents of that file. AnyOwl then puts an invisible character after each `@`. |
| `env` | Variables that are set for the program with every question. `{{…}}` works here too. A variable whose value comes out empty is not set. They are not set for `check`, `signedIn`, `models` and `usage`. |
| `models` | How the program lists its models without asking a model: `args`, `say`, `when`, `each`, `id`, `title`, and, if the program says which model it uses when none is chosen, `usual` (its `id`) and `real` (the path to the full name). `called` is a pattern and its replacement, to show a full name in the way people say it. `line` is for a program that writes its list for people: see [Plan, account and money](#plan-account-and-money) |
| `usage` | How the program says how much of the plan is used. See [Plan, account and money](#plan-account-and-money). Without `limits`, people cannot limit an app to a part of their plan. |
| `kinds` | The program's tools, grouped by what they do: `read`, `file` (changes a file), `command`, `web` |
| `reply` | For a program that asks for permission: `yes`, `no`, `else` (the answer to any other request), `stop` |

### Words while they are written

Some programs give the whole answer in one piece when they are asked in the simple way, but offer another way that gives each word at once: the person's program is spoken to in lines of JSON-RPC, as an editor does. `live` describes that way. `args`, `read`, `reply` and `forget` in it are used in place of those outside. The rest of the adapter counts for both ways.

| | |
| --- | --- |
| `official` | The page where the owner documents this way |
| `if` | When it can be used. Everything that is promised for the usual way must be true here too: the same question with the same settings, and no tool more. |
| `extra` | Which of the person's own arguments also work here, each with a value. With any other argument the question goes the usual way. |
| `talk` | The lines to say, in order. A line with an `id` is answered before the next one is said. What comes to nothing in a line is left out. One line has `ask`: it is the question. |
| `look` | For a program that cannot be told to leave out the person's own settings. `at` is where the answer lists the settings, `from` is who set each one, and `not` names those who are not the person. `may` lists the settings that do no harm here. If the person set anything else, the question goes the usual way, and the page says which setting it was. `marks` are conditions for the lines that follow, true if one of these settings is there. `closed` makes a value that switches off every member of a list, for example every connected tool. |
| `find` | Takes values from the answer, for the lines that follow |
| `after` | A command for a new conversation that is kept, for example to put it into the program's archive |

Rules for `read` can say three more things here. `used` gives the tokens as they are counted. If it has a `name`, and the program used tokens for this answer without writing a word, the AI tried to use a tool that is not there, and AnyOwl ends the question. `asks` and `sums` tell when that counts: `asks` from here on, `sums` not while the program sums up a long conversation.

Until the question itself was said, nothing is lost. If the program says something unexpected before that, or takes longer than 20 seconds, AnyOwl ends it and asks in the usual way. An AnyOwl that does not know `live` always uses the usual way.

`internal/ai/live_test.go` tests this with the real program. The most important test compares what the model receives in both ways: it must be the same, whatever the person set for themselves.

### Opened before the question

With `ahead`, AnyOwl opens the program a little before a question is likely: when an app says that the person began to write, and after an answer in a conversation. The program then waits at the point where it is given the question. It is one program to one question, as always, and is told nothing until then. At most two wait at a time, each for two minutes at most. If anything about the question is another than expected, that program is closed and a new one is opened.

`read` lists the files that the program reads when it begins, in which a person signs in or changes a setting. If one of them changed since, the program is not used. `env` names the variable for the program's folder, `usual` is where it is under the person's folder, and `at` is a part of a JSON file that alone counts.

Give it only to a program that asks no AI and no company for anything that counts before it has the question, and that begins its answer sooner this way. `internal/ai/ahead_test.go` tests both. An AnyOwl that does not know `ahead` opens the program when the question comes.

### Plan, account and money

`account` is asked about once an hour, `usage` every few minutes while the page is open. Both are lists of questions that ask no model and cost nothing. Use only what the company offers for this: a command of its program, or an address in its API documentation. Never read a file with a sign-in.

Everything that the company's own page shows and that its program or API can say belongs on the AnyOwl page.

| Field | What it means |
| --- | --- |
| `run`, `say`, `when` | What to ask a program, as in `signedIn`. `framed` is for a program that puts the length before each message. `from` is the first version that can. |
| `line` | For a program that answers in words for people: a pattern with names, as `Logged in as (?P<who>\S+)`. The named parts are then the fields of the answer. |
| `get` | What to ask a company with the person's key: a path at the host of `address`, or a full address of the same company. `post` sends it as POST. `{{month}}`, `{{since}}` and `{{now}}` are this month, its beginning and now, in seconds; `{{since_day}}` and `{{now_day}}` are the same as dates. |
| `who`, `of`, `plan`, `ends` | Where the account, the organization, the plan and the end of what is paid for stand. `plans` gives the company's own names for the plans. |
| `limits` | One entry for each kind of limit. How much is used: `used` or `left` in percent (or with `all`, the number that means all of it, such as 1), or else `part` or `rest`, with `whole` and `in` (the currency). How long it lasts: `kind`, with `kinds` for words that do not say it. `resets`, `model` (a limit for one model only) and `name` (what the company calls it). |
| `money` | One entry for each amount: `amount`, `less` (taken from it), `whole`, `in`, `resets`. `kind` is `balance`, `beyond` (used beyond the plan), `included` (left of what the plan includes), `resets` (times a limit can start again), `spent`, `tokens` or `worth`. `last` says over how long: `day`, `week`, `month`, `30 days`. `sum` adds up all members. |

`each` goes through a list, or through the members of an object: `a > b` is every `b` in every `a`, and `[a]` is `a` alone. In every `b` of a list, `^` is the `a` that it stands in. `where` selects some of them. `a|b` is `a`, or else `b`. `=words` are those words themselves. `per` is how many make one: 100 for cents.

If the answer has another shape than you know, AnyOwl writes the names of its fields into `answers.json` in its folder, and never a value. Add every shape that you know to `internal/ai/tell_test.go`, with made-up people and numbers.

### Reading the program's output

Each rule in `read` has two parts. `when` describes what the line must look like: a path and its value, one of several values, `"*"` for "exists", `null` for "does not exist", or `{"not": [...]}` for "exists, and is none of these". `is` says what the line means:

| `is` | `get` |
| --- | --- |
| `session` | `id`: the program's own name for the conversation |
| `model` | `id` |
| `tools` | `list`: the tools that the program says it has. `name`: some that do not matter. |
| `delta` | `text`: the next part of the answer |
| `text` | `text`: a whole answer; the last one counts |
| `tool` | `id`, `name`: the program uses a tool. `what`: paths to the words that say what the tool works on. |
| `result` | `id`, and `failed` or `code` |
| `ask` | `id`, `name`, `input`: the program asks for permission |
| `unknown` | `id`: the program asks for something that AnyOwl does not support. The answer is `reply.else`. |
| `done` | `text`; `failed` or `ok`; `words`; `in`, `out` (tokens; `+` adds several paths); `cached` (the part of `in` that the AI had read before and took from its cache); `since`: the word `conversation`, if these numbers are for the whole conversation so far and not for this question alone |
| `fail` | `words`. A program that goes on after this is ended after five seconds. |

With `each`, the rule applies to every member of a list. `where` selects some of them. A path that begins with `/` starts again at the top of the line.

Also protect against things that you do not know yet. Write a rule for every kind of thing that the program does, and one with `not` for kinds that do not exist yet. Then a new version cannot do something without AnyOwl seeing it.

If no folder is given, the program runs in an empty folder that is new for each question. A program that continues a conversation always runs in the same folder.

If a program has no argument for instructions, put `{{instruction}}` at the beginning of its `input`. If it does not name its tools at the start, your test must show that it has none.

## Testing an adapter

```
go test ./internal/ai ./adapters
```

This checks that every adapter is complete. For a program, the attacks in `internal/ai/cli_test.go` are the real test. They run the program itself with a simulated AI in place of its company. The simulated answers try everything that text from a stranger could make an AI try. Add your program to the table at the top of that file. CI installs it and runs the attacks on Windows, Mac and Linux.

To find out which versions an adapter fits, run the workflow `versions` with the name of the AI and the first version to try. It installs every version since then and attacks each one. No account is used.

Every day the workflow `watch` looks for new versions of the programs. A version that passes everything goes into `tested`. For one that does not, it opens an issue. It also reads the pages on which the companies say how to install their programs (`.github/pages.json`), and opens an issue when a command there is new, changed or gone. After you looked at it, write down what the pages say now: `node .github/watch.mjs pages write`.

If you have an account for the AI, also run `anyowl check <ai>`. It prints a report that contains nothing private: put it into the pull request.

## How a change reaches people

When an adapter changes on `main`, the workflow `adapters` does the rest:

1. It tries the changed adapter on Windows, Mac and Linux, in this AnyOwl and in every AnyOwl that is out.
2. It puts all adapters into one file with a number that only goes up.
3. It takes the AnyOwl that people have, on each system, and shows that it uses this file, and that it refuses one that is broken, changed, older or signed by somebody else.
4. After the owner's approval, it signs the file and puts it on GitHub, in the release `adapters`.

Every AnyOwl reads that file once a day. It checks the signature, and then uses the new adapters without a restart. The person can switch this off, or go back to the adapters that came with their AnyOwl, in the settings.

- **An older AnyOwl may not know a word that you add to the format.** It cannot read such an adapter, and goes on with the one it has. So use what is there already, if you can. If an older AnyOwl may safely do without the word, add it to `extra` in `pack/adapters/main.go`: then the file holds the adapter twice, with the word and without it.
- **To take a change back**, change the file back. That makes a new file with the old content and a higher number.
- When only a number was added to `tested`, nothing is given out: such a version runs anyway after its `check`. The number goes along with the next change.
