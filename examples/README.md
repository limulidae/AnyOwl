# Examples

You can copy any example. Each is one or two files, and the comments say what to change. All examples run in our tests on every change to AnyOwl.

**For a website**: a complete small chat site.

| | Uses |
| --- | --- |
| [chat-site](chat-site) | Node, with the package `anyowl` |
| [python-site](python-site) | Python with the package `anyowl` and Starlette. The connected computers are stored in a database. |
| [php-site](php-site) | PHP, no packages |
| [java-site](java-site) | Java, no packages |
| [csharp-site](csharp-site) | ASP.NET, no packages |
| [go-site](go-site) | Go, no packages |
| [smallest-site](smallest-site) | The minimum, to show how little code is needed. Not for real use. |

**For a program on the person's own computer**: a program that summarizes a text file, in [program](program). JavaScript and Python use their packages. PHP, Java, C# and Go use no packages.

## What the sites have in common

They listen at `127.0.0.1` on `PORT`. They treat every user as the same person. They show the page in `chat-site/public`. The page needs only these requests:

| | |
| --- | --- |
| `GET /api/me` | `{"linked": true, "status": {…}}`: the last `status` of the person's computer while it is connected, otherwise `null` |
| `POST /api/link` | `{"code", "site", "open"}`: a new code, the WebSocket address of the site, and the address that opens AnyOwl (`anyowl://link?…`) |
| `POST /api/ask` | `{"id", "text", "after"}` returns one event per line, as AnyOwl sends them (`application/x-ndjson`) |
| `POST /api/stop` | `{"id"}` stops the question |

When the person who asked closes the page, the question is stopped. To use an example in your own site, replace `me` with your sign-in, and replace the map of tokens with your database.

## Try them

```
sh test/examples.sh php-site      runs the protocol's test cases against it
node test/programs.mjs sum-up.php runs it with a simulated AI
```
