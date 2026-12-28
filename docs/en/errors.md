# Every error

An error has a `code` for your program, a `message` that says what happened, and a `fix` that says what to do. Both are fit to be shown to people; with `lang` you choose the language. The last column is the HTTP status at the local door.

| `code` | `message` | `fix` | |
| --- | --- | --- | --- |
| `ai_failed` | The AI did not manage to answer. | Try again. `said` holds the AI's own words. | 502 |
| `limit_used_up` | This AI's own allowance is used up for now. | Wait until it comes back, or have the person choose another AI for this app. | 429 |
| `ai_too_new` | The AI's program is newer than any adapter here, so it is not run. | The person can update the adapters, or go back to a version that is known. | 503 |
| `ai_too_old` | The AI's program is too old to be held safely. | The person updates it. | 503 |
| `bad_request` | The question is not written the way it has to be. | `said` names the field. | 400 |
| `blocked` | Something in the text told the AI to use this computer. It was held back, and the answer was thrown away. | Look at where the text comes from. Asking the same again gives the same. | 422 |
| `busy` | Too many questions are waiting. | Ask again when some are answered. | 429 |
| `cannot` | The AI that answers this app cannot do that. | Look at what each AI can do (`can` in the status), or ask for less. | 422 |
| `daily_limit` | This app has asked as often as the person lets it in a day. | It starts again at midnight. The person can raise the number. | 429 |
| `no_ai` | There is no AI on this computer that can answer. | The person sets one up on the management page. | 503 |
| `not_allowed` | The person has not given this app that right. | Ask for it: connect again with `needs`. | 403 |
| `not_found` | There is nothing by that name here. | A question is kept for 20 minutes after it is answered, a conversation for 60 days. | 404 |
| `not_linked` | This app is not linked here, or was unlinked. | Connect again. | 401 |
| `not_signed_in` | The person is not signed in to this AI. | They sign in on the management page. | 503 |
| `paused` | The person has paused this. | They can go on from the management page. | 503 |
| `share_used_up` | This app may use the plan only up to a point, and that is reached. | It goes on when the plan starts anew. The person can raise the share. | 429 |
| `stopped` | The question was stopped. | Nothing to do: the app or the person stopped it. | 409 |
| `took_too_long` | The answer took longer than allowed. | Ask for less at once, or give `minutes`. | 504 |

The packages add three of their own: `not_running` (ai-porter is not running on this computer), `refused` (the person said no) and `computer_off` (none of the person's computers is connected to the site).
