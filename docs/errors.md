# All errors

Every error has three parts. `code` is for your program. `message` says what happened, and `fix` says what to do. These two are for the person who uses your app: show them one after the other. They are in English. If your app speaks another language, write your own text for each `code`.

The number is the HTTP status that programs on the same computer get. The text after the arrow is for you, the developer.

| Code | What people read |
| --- | --- |
| `ai_failed`<br>502 | The AI could not answer. Try again in a moment.<br>→ `said` holds the AI's own words. Only programs on the same computer get them. |
| `limit_used_up`<br>429 | You have reached this AI's usage limit for now. Wait until the limit resets, or choose another AI for this app on the AnyOwl page. |
| `ai_too_new`<br>503 | The AI's program is newer than the versions AnyOwl knows, so AnyOwl did not run it. Look for new adapters on the AnyOwl page, under AI. |
| `ai_too_old`<br>503 | The AI's program is too old for AnyOwl to limit it safely. Update the program. The AnyOwl page shows how, under AI. |
| `bad_request`<br>400 | AnyOwl does not understand what this app sent. The developer of the app has to fix this.<br>→ `said` names the field. |
| `blocked`<br>422 | Something in the text told the AI to use this computer. AnyOwl blocked it and deleted the answer. Check where the text came from. If you ask the same again, the result will be the same. |
| `busy`<br>429 | Too many questions are waiting. Try again when some of them are answered. |
| `cannot`<br>422 | The AI for this app cannot do that. Choose another AI for this app on the AnyOwl page.<br>→ Look at `can` in the status before you ask. |
| `daily_limit`<br>429 | This app has reached its limit for today. The limit resets at midnight. You can raise it on the AnyOwl page. |
| `no_ai`<br>503 | No AI on your computer is ready. On the AnyOwl page, under AI, turn one on or set one up. |
| `not_allowed`<br>403 | You have not allowed this app to do that. You can allow it on the AnyOwl page, under this app.<br>→ To ask for it, connect again with `needs`. |
| `not_found`<br>404 | This does not exist any more. Please start again.<br>→ A question is kept for 20 minutes after the answer, a conversation for 60 days, a request to link for 15 minutes. The AI's own program may delete a conversation earlier. |
| `not_linked`<br>401 | This app is not connected to AnyOwl. Connect it again.<br>→ The token does not work any more. Delete it and connect again. |
| `not_signed_in`<br>503 | You are not signed in to this AI on your computer. Sign in on the AnyOwl page, under AI. |
| `paused`<br>503 | AnyOwl is paused, for this app or for all apps. Press Resume on the AnyOwl page. |
| `share_unknown`<br>503 | AnyOwl cannot see how much of your plan is used, so it did not ask your AI. Try again in a few minutes, or remove this limit on the AnyOwl page.<br>→ The person limited this app to a part of their plan. |
| `share_used_up`<br>429 | This app has reached the part of your plan that you allowed. It can go on when the plan resets. You can raise the limit on the AnyOwl page. |
| `stopped`<br>409 | The question was stopped. Ask again if you still want an answer.<br>→ The app or the person stopped it. |
| `too_long`<br>413 | The question is too long. Ask about less text at once.<br>→ `text` can have 8 MB, `system` 400 KB, and one question 32 MB in all. |
| `took_too_long`<br>504 | The answer took too long. Ask for less at once.<br>→ Set `minutes` to allow more time. |
| `wrong_format`<br>502 | The answer of the AI does not have the format that this app needs. Try again, or choose another AI for this app on the AnyOwl page.<br>→ Only questions with a `schema` get this error. `said` tells programs on the same computer what is wrong. |

The packages add three codes of their own: `not_running` (AnyOwl is not running on this computer), `refused` (the person did not allow the app) and `computer_off` (no computer of this person is connected to the website). An app on a phone [has a few more](phone.md#in-a-web-app).
