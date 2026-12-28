# Every error

An error has a `code` for your program, a `message` that says what happened, and a `fix` that says what to do. Both are written for the person who uses your app: show them as they are, one after the other. With `lang` you choose the language. The number is the HTTP status at the local door, and what follows the arrow is for you.

| Code | What people read |
| --- | --- |
| `ai_failed`<br>502 | The AI did not manage to answer. Try again in a moment.<br>→ `said` holds the AI's own words. Only programs on the same computer get them. |
| `limit_used_up`<br>429 | This AI's allowance is used up for now. Wait until it comes back, or choose another AI for this app on AnyOwl's page. |
| `ai_too_new`<br>503 | The AI's program is newer than AnyOwl knows, so it was not run. Look for newer adapters on AnyOwl's page, under AI. |
| `ai_too_old`<br>503 | The AI's program is too old to be held safely. Update it. AnyOwl's page shows how, under AI. |
| `bad_request`<br>400 | This app asked in a way AnyOwl does not understand. Whoever makes the app has to mend it.<br>→ `said` names the field. A question may have 32 MB in all. |
| `blocked`<br>422 | Something in the text told the AI to use this computer. It was held back, and the answer was thrown away. Look at where the text comes from. Asking the same again will not help. |
| `busy`<br>429 | Too many questions are waiting. Try again when some are answered. |
| `cannot`<br>422 | The AI that answers this app cannot do that. Choose another AI for this app on AnyOwl's page.<br>→ Look at `can` in the status before you ask. |
| `daily_limit`<br>429 | This app has used up its questions for today. It starts again at midnight. You can raise the number on AnyOwl's page. |
| `no_ai`<br>503 | There is no AI on your computer that can answer yet. Set one up on AnyOwl's page, under AI. |
| `not_allowed`<br>403 | You have not allowed this app to do that. You can allow it on AnyOwl's page, at this app.<br>→ To ask for it, connect again with `needs`. |
| `not_found`<br>404 | That is not there any more. Start anew.<br>→ A question is kept for 20 minutes after it is answered, a conversation for 60 days, a wish to be linked for 15 minutes. |
| `not_linked`<br>401 | This app is not linked with AnyOwl. Link it again.<br>→ The token is worth nothing any more: throw it away and connect. |
| `not_signed_in`<br>503 | You are not signed in to this AI on your computer. Sign in on AnyOwl's page, under AI. |
| `paused`<br>503 | AnyOwl is paused, for this app or for all. Press Go on, on AnyOwl's page. |
| `share_used_up`<br>429 | This app may use only a part of your plan, and that part is used up. It goes on when the plan starts anew. You can raise the share on AnyOwl's page. |
| `stopped`<br>409 | The question was stopped. Ask again if you still want an answer.<br>→ The app or the person stopped it. |
| `took_too_long`<br>504 | The answer took longer than allowed. Ask for less at once.<br>→ `minutes` gives it more time. |

The packages add three of their own: `not_running` (AnyOwl is not running on this computer), `refused` (the person said no) and `computer_off` (none of the person's computers is connected to the site).
