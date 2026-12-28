# 所有錯誤

每個錯誤都有給程式看的 `code`、說發生什麼事的 `message`、說接下來怎麼辦的 `fix`。後兩個可以直接給人看，語言用 `lang` 選。最後一欄是本機的門回的 HTTP 狀態碼。

| `code` | `message` | `fix` | |
| --- | --- | --- | --- |
| `ai_failed` | AI 這次沒有答成。 | 等一下再試一次。 | 502 |
| `limit_used_up` | 這個 AI 的用量到上限了。 | 等它恢復，或到 AnyOwl 的頁面替這個 app 換一個 AI。 | 429 |
| `ai_too_new` | 這個 AI 的程式版本太新，AnyOwl 還不認得，所以沒有執行。 | 到 AnyOwl 的頁面，在 AI 那一頁找新的 adapter。 | 503 |
| `ai_too_old` | 這個 AI 的程式版本太舊，沒辦法安全地限制它。 | 更新它。AnyOwl 頁面的 AI 那一頁有做法。 | 503 |
| `bad_request` | 這個 app 的問法 AnyOwl 看不懂。 | 要由做這個 app 的人修正。 | 400 |
| `blocked` | 文字裡有東西叫 AI 去動這台電腦，已經擋下，這次的回答也丟掉了。 | 看看這段文字是哪裡來的。照原樣再問，結果一樣。 | 422 |
| `busy` | 排隊的問題太多了。 | 等前面的答完再試。 | 429 |
| `cannot` | 回答這個 app 的 AI 做不到這件事。 | 到 AnyOwl 的頁面替這個 app 換一個 AI。 | 422 |
| `daily_limit` | 這個 app 今天的次數用完了。 | 半夜歸零。你可以在 AnyOwl 的頁面調高次數。 | 429 |
| `no_ai` | 你的電腦上還沒有能回答的 AI。 | 到 AnyOwl 的頁面，在 AI 那一頁裝好一個。 | 503 |
| `not_allowed` | 你沒有允許這個 app 做這件事。 | 可以到 AnyOwl 的頁面，在這個 app 那裡允許。 | 403 |
| `not_found` | 這個已經不在了。 | 請重新開始。 | 404 |
| `not_linked` | 這個 app 沒有連結 AnyOwl。 | 請重新連結。 | 401 |
| `not_signed_in` | 你的電腦上還沒登入這個 AI。 | 到 AnyOwl 的頁面，在 AI 那一頁登入。 | 503 |
| `paused` | AnyOwl 暫停中，可能是這個 app，也可能是全部。 | 到 AnyOwl 的頁面按「恢復」。 | 503 |
| `share_used_up` | 你只讓這個 app 用到方案的一部分，現在到了。 | 方案重新計算後就能繼續。你可以在 AnyOwl 的頁面調高比例。 | 429 |
| `stopped` | 這個問題被停掉了。 | 還想要答案的話，再問一次。 | 409 |
| `took_too_long` | 回答超過了時間上限。 | 一次問少一點。 | 504 |

套件自己另外有三個：`not_running`（這台電腦的 AnyOwl 沒有在跑）、`refused`（使用者拒絕）、`computer_off`（使用者沒有任何一台電腦連著這個網站）。
