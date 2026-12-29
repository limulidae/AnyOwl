# Contributing

Issues and pull requests are welcome. Before you start a large change, open an issue.

## Three rules without exceptions

1. **Use official ways only.** AnyOwl reaches an AI only in a way that its company or maker offers and documents for other programs. This means the unmodified program with the person's own sign-in, the official API with a key, or a model on the person's computer. AnyOwl never reads a login, a token or a cookie. It never imitates another program. It never uses a protocol that its owner has not documented. We do not accept a change that breaks this rule, even if it works well.
2. **An app gets only the answers.** That means only text, until the person allows more. Every new way to reach AnyOwl must go through the same code (`internal/desk`), with the same permissions and limits.
3. **Say it clearly.** AnyOwl never drops, replaces or weakens something without telling the person or the app. An error says what happened and what to do.

## Add an AI

You need one JSON file and no code: [adapters/README.md](../adapters/README.md). Then run `go test ./adapters ./internal/ai`. If you have an account for this AI, also run `anyowl check <ai>`. If the AI can work in folders, also run `node test/real.mjs <ai>`. Say in the pull request whether you did this.

## Work on the program

You need Go 1.24 and nothing else. The program has no dependencies. Please keep it that way.

```sh
go build -o anyowl . && ANYOWL_HOME=/tmp/owl ./anyowl run     # runs beside the AnyOwl you use
go vet ./... && go test ./...
node --test                                  # in clients/js
python -m unittest discover -s tests         # in clients/python
sh test/examples.sh && node test/programs.mjs
node docs/build.mjs                          # builds the documentation into site/
sh test/keys.sh                              # before you push: no key or password in the code
```

Some tests try to attack through an AI. They use the real Claude Code and Codex with a simulated AI (`test/standin`), so they need no account. If these programs are not installed, the tests are skipped. Never put an account, a key or a plan into a test.

| | |
| --- | --- |
| `spec` | the protocol, its errors and its test conversations |
| `adapters` | everything that AnyOwl knows about each AI |
| `internal/ai` | runs an adapter: a program, or an API |
| `internal/desk` | every question goes through here: permissions, limits, order, stopping |
| `internal/line`, `internal/web` | websites; programs on the same computer, and the AnyOwl page |
| `internal/keep`, `internal/boot`, `internal/update` | stored data; starting and installing; newer adapters |
| `clients`, `examples` | packages, and complete programs to copy |

If you change the protocol, change `spec/README.md`, the schemas, both packages and `docs` in the same pull request.

## Releases

**Only the owner of AnyOwl decides that there is a release, and its version number.** Nobody else picks a number, writes it into `pack/VERSION`, starts a release or publishes anything, not even as a test. This holds for coding agents too.

A push to `main` only runs the tests. When the owner has decided:

1. The number goes into `pack/VERSION`, `node docs/images/buttons.mjs` turns the buttons of the front page into downloads, `CHANGELOG.md` says what is new, and the texts stop saying that there is no release yet. This changes nothing but texts. It is pushed to the branch `release-` and the number, for example `release-0.1.0`, and not to `main`. If `main` moves on, it is merged into this branch.
2. When `test`, `store`, `apple` and `keys` have passed for the newest commit on `main`, the owner opens the workflow [release](https://github.com/limulidae/AnyOwl/actions/workflows/release.yml), presses **Run workflow** and types the number.
3. The workflow checks all this with `pack/ready.sh` and waits for the owner's approval. Then it signs the files, installs them on every system, puts them on GitHub with the tag if the owner has switched this on, and moves `main` to this commit.
4. It downloads them again as the front page says, and waits for the owner's second approval. Then it sends them to Homebrew, WinGet and the Microsoft Store.

To rehearse this, press **Run workflow** without a number. It does the same and publishes nothing.

## Language

Everything in this repository is written in simple English. Only the AnyOwl page is translated. Its texts are in `internal/web/page/words/`, with one file for each language.
