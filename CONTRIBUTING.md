# Contributing

Issues and pull requests are welcome, in English or Chinese. For something large, open an issue first.

## Three rules that do not bend

1. **Only by the front door.** ai-porter reaches an AI by what its owner offers and documents for other programs: the unmodified program with the person's own sign-in, the official API with a key, or a model on their computer. It never reads a login, a token or a cookie, never imitates another program, and never speaks a protocol its owner has not documented. A change that does is not taken, however well it works.
2. **Lend the AI, nothing else.** An app has words and nothing more until the person says so. Whatever new way in there is goes through the same door (`internal/desk`), with the same rights and limits.
3. **Say it plainly.** Nothing is dropped, swapped or made weaker without a word. An error says what happened and what to do.

## Adding an AI

One JSON file, no code: [adapters/README.md](adapters/README.md). Then `go test ./adapters ./internal/ai`, and `ai-porter check <ai>` with your own account if you have one. Say in the pull request whether you did.

## Working on the program

Go 1.24 and nothing else; there are no dependencies, and it should stay so.

```sh
go build . && AI_PORTER_HOME=/tmp/porter ./ai-porter run     # beside the one you use
go vet ./... && go test ./...
node --test                                  # in clients/js
python -m unittest discover -s tests         # in clients/python
sh test/examples.sh && node test/programs.mjs
node docs/build.mjs                          # the documentation, into site/
```

The tests that attack an AI use the real Claude Code and Codex with a stand-in for their companies (`cmd/standin`), so they need no account. They are skipped where the programs are not installed. Never put an account, a key or a plan into a test.

| | |
| --- | --- |
| `spec` | the protocol, its errors and its test conversations |
| `adapters` | what ai-porter knows of each AI, and all of it |
| `internal/ai` | runs an adapter: a program, or an API |
| `internal/desk` | the one door: rights, limits, order, stopping |
| `internal/line`, `internal/web` | websites, and programs on the same computer, with the person's page |
| `internal/keep`, `internal/boot`, `internal/update` | what is kept; starting and installing; newer adapters |
| `clients`, `examples` | packages, and whole programs to copy |

A change to the protocol goes into `spec/README.md`, the schemas, both packages, `docs/en` and `docs/zh-TW` in the same pull request. If you write only one of the two languages, say so, and somebody will help.
