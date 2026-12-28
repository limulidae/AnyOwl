# Cases

Conversations that every website's door must get right, as data. Each file is a list of steps, played from the top:

| Step | |
| --- | --- |
| `{ "porter": { … } }` | The porter says this |
| `{ "site": { … } }` | The site must say this. `"*"` stands for anything that is there; more fields than these are fine. |
| `{ "line": "opens" }`, `{ "line": "breaks" }` | The porter calls, or its line is cut without a word |
| `{ "line": "closed" }` | The site must have closed the line |
| `{ "do": "…" }` | Something a person does at the site: `ask` a question, `stop` it |
| `{ "shows": "…" }` | What the person must see then |

`$name` in what the site says is kept, and is put in where it comes up again. `$code` is a fresh code from the site.

`ai-porter check-site <address> <code>` plays them against your site while you do the person's part. The tests of ai-porter play them against the built-in demo.
