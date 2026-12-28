# Every error

An error has a `code` for your program, a `message` that says what happened, and a `fix` that says what to do. Both are fit to be shown to people; with `lang` you choose the language. The last column is the HTTP status at the local door.

| `code` | `message` | `fix` | |
| --- | --- | --- | --- |
| `ai_failed` | The AI did not manage to answer. | Try again in a moment. | 502 |
| `limit_used_up` | This AI's allowance is used up for now. | Wait until it comes back, or choose another AI for this app on AnyOwl's page. | 429 |
| `ai_too_new` | The AI's program is newer than AnyOwl knows, so it was not run. | Look for newer adapters on AnyOwl's page, under AI. | 503 |
| `ai_too_old` | The AI's program is too old to be held safely. | Update it. AnyOwl's page shows how, under AI. | 503 |
| `bad_request` | This app asked in a way AnyOwl does not understand. | Whoever makes the app has to mend it. | 400 |
| `blocked` | Something in the text told the AI to use this computer. It was held back, and the answer was thrown away. | Look at where the text comes from. Asking the same again will not help. | 422 |
| `busy` | Too many questions are waiting. | Try again when some are answered. | 429 |
| `cannot` | The AI that answers this app cannot do that. | Choose another AI for this app on AnyOwl's page. | 422 |
| `daily_limit` | This app has used up its questions for today. | It starts again at midnight. You can raise the number on AnyOwl's page. | 429 |
| `no_ai` | There is no AI on your computer that can answer yet. | Set one up on AnyOwl's page, under AI. | 503 |
| `not_allowed` | You have not allowed this app to do that. | You can allow it on AnyOwl's page, at this app. | 403 |
| `not_found` | That is not there any more. | Start anew. | 404 |
| `not_linked` | This app is not linked with AnyOwl. | Link it again. | 401 |
| `not_signed_in` | You are not signed in to this AI on your computer. | Sign in on AnyOwl's page, under AI. | 503 |
| `paused` | AnyOwl is paused, for this app or for all. | Press Go on, on AnyOwl's page. | 503 |
| `share_used_up` | This app may use only a part of your plan, and that part is used up. | It goes on when the plan starts anew. You can raise the share on AnyOwl's page. | 429 |
| `stopped` | The question was stopped. | Ask again if you still want an answer. | 409 |
| `took_too_long` | The answer took longer than allowed. | Ask for less at once. | 504 |

The packages add three of their own: `not_running` (AnyOwl is not running on this computer), `refused` (the person said no) and `computer_off` (none of the person's computers is connected to the site).
