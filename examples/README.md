# Examples

Copy any of them; each is a file or two, and its comments say what to change. All of them are run on every change to AnyOwl, so what stands here works.

**For a website**, the whole of a small chat site:

| | Uses |
| --- | --- |
| [chat-site](chat-site) | Node, with the package `anyowl` |
| [python-site](python-site) | Python with the package `anyowl`, Starlette, and the links in a database |
| [php-site](php-site) | PHP alone |
| [java-site](java-site) | Java alone |
| [csharp-site](csharp-site) | ASP.NET alone |
| [go-site](go-site) | Go alone |
| [smallest-site](smallest-site) | The least there can be, to see how little it is. Not for real use. |

**For a program on the person's own computer**, one that sums up a text file, in [program](program): JavaScript and Python with their packages; PHP, Java, C# and Go with nothing.

## What the sites have in common

They listen at `127.0.0.1` on `PORT`, have everyone be one person, and show the page in `chat-site/public`, which needs only this:

| | |
| --- | --- |
| `GET /api/me` | `{"linked": true, "status": {…}}`: the last `status` of the person's computer while it is connected, else `null` |
| `POST /api/link` | `{"code", "site", "open"}`: a fresh code, the address of the door, and the `anyowl://link?…` address |
| `POST /api/ask` | `{"id", "text", "after", "lang"}` gives one event to a line, as the owl tells them (`application/x-ndjson`) |
| `POST /api/stop` | `{"id"}` stops it |

When whoever asked goes away, the question is stopped. To put one into a site of your own, put your sign-in in the place of `me` and your database in the place of the map of tokens.

## Trying them

```
sh test/examples.sh php-site      plays the protocol's cases against it
node test/programs.mjs sum-up.php runs it with an AI that only pretends
```
