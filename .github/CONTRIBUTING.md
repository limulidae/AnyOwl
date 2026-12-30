# Contributing

Issues and pull requests are welcome. Before you start a large change, open an issue.

## Three rules without exceptions

1. **Use official ways only.** AnyOwl reaches an AI only in a way that its company or maker offers and documents for other programs. This means the unmodified program with the person's own sign-in, the official API with a key, or a model on the person's computer. AnyOwl never reads a login, a token or a cookie. It never imitates another program. It never uses a protocol that its owner has not documented. We do not accept a change that breaks this rule, even if it works well.
2. **An app gets only the answers.** That means only text, until the person allows more. Every new way to reach AnyOwl must go through the same code (`internal/desk`), with the same permissions and limits.
3. **Say it clearly.** AnyOwl never drops, replaces or weakens something without telling the person or the app. An error says what happened and what to do.

## Add an AI

You need one JSON file and no code: [adapters/README.md](../adapters/README.md). Then run `go test ./adapters ./internal/ai`. If you have an account for this AI, also run `anyowl check <ai>`. If the AI can work in folders, also run `node test/real.mjs <ai>`. Say in the pull request whether you did this.

## Work on the program

You need Go 1.24 and nothing else. The program has one dependency, [Pion](https://github.com/pion/webrtc): it builds the direct connection to an app on a phone. Only `internal/phone` uses it. Please add no other. After an update of it, run `go test . -run Licence -update`.

```sh
go build -o anyowl . && ANYOWL_HOME=/tmp/owl ./anyowl run     # runs beside the AnyOwl you use
go vet ./... && go test ./...
node --test                                  # in clients/js
python -m unittest discover -s tests         # in clients/python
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
| `internal/phone`, `meet` | apps on the person's phone; the meeting point where phone and computer find each other |
| `internal/keep`, `internal/boot`, `internal/update` | stored data; starting and installing; newer adapters |
| `clients` | the packages for developers. Complete apps to copy are in [their own repository](https://github.com/limulidae/anyowl-sample-apps) |

If you change the protocol, change `spec/README.md`, the schemas, both packages and `docs` in the same pull request.

## Releases

**Only the owner of AnyOwl starts a release and approves it.** Nobody else presses "release", approves it, pushes a tag or publishes anything, not even as a test. This holds for coding agents too.

Before a release, whoever changes something for the people who use AnyOwl writes it down:

1. `CHANGELOG.md` begins with **Unreleased**. Under it stands what is new since the last version, in words for the people who use AnyOwl. If it begins with a version, begin a new **Unreleased** above that.
2. `pack/new.json` says in one line what is new, in each language of the page. Everybody who has an older AnyOwl sees this line on the page, beside the button **Update**.

**The next version has no number until the owner asks for it.** Until then no number stands anywhere, and nobody proposes one. When the owner asks, the number takes the place of **Unreleased** in `CHANGELOG.md`, and goes into `pack/new.json`. If there are only fixes, the last digit goes up. If something new came, the middle one goes up and the last one begins again at 0. The first digit is the owner's decision.

GitHub does everything else:

1. The owner opens the workflow [release](https://github.com/limulidae/AnyOwl/actions/workflows/release.yml), presses **Run workflow** and chooses **Release the next version**. The page of this run shows the number and what is new. It stops if nothing is new, if the number does not follow the last one, or if `test`, `store`, `apple` or `keys` have not passed (`pack/ready.sh`).
2. The owner approves, once. The files are signed and installed on every system. If the owner has switched this on, they appear on GitHub with the tag, and the front page and `pack/VERSION` change with them (`pack/texts.sh`).
3. The files are downloaded again as the front page says. If that works, they go to Homebrew, WinGet and the Microsoft Store without another question. If anything fails before that, nothing is sent (`pack/wait.sh`).

**To try out a change without a release**, choose **Try it out**. It makes the same files from the newest code and installs them on every system, and publishes nothing. The page of the run has a download for each kind of computer. It installs over the AnyOwl you have, and the next version installs over it.

## Language

Everything in this repository is written in simple English. Only the AnyOwl page is translated. Its texts are in `internal/web/page/words/`, with one file for each language.
