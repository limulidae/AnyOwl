# 所有錯誤

每個錯誤都有給程式看的 `code`、說發生什麼事的 `message`、說接下來怎麼辦的 `fix`。後兩個是寫給使用你 app 的人看的，照原樣接在一起顯示就好，語言用 `lang` 選。數字是本機的門回的 HTTP 狀態碼，箭頭後面的話是給你看的。

| 代碼 | 使用者看到的話 |
| --- | --- |
| `ai_failed`<br>502 | AI 這次沒有答成。等一下再試一次。<br>→ `said` 是 AI 自己說的原因，只給同一台電腦上的程式。 |
| `limit_used_up`<br>429 | 這個 AI 的用量到上限了。等它恢復，或到 AnyOwl 的頁面替這個 app 換一個 AI。 |
| `ai_too_new`<br>503 | 這個 AI 的程式版本太新，AnyOwl 還不認得，所以沒有執行。到 AnyOwl 的頁面，在 AI 那一頁找新的 adapter。 |
| `ai_too_old`<br>503 | 這個 AI 的程式版本太舊，沒辦法安全地限制它。更新它。AnyOwl 頁面的 AI 那一頁有做法。 |
| `bad_request`<br>400 | 這個 app 的問法 AnyOwl 看不懂。要由做這個 app 的人修正。<br>→ `said` 會指出是哪個欄位。一個問題全部最多 32 MB。 |
| `blocked`<br>422 | 文字裡有東西叫 AI 去動這台電腦，已經擋下，這次的回答也丟掉了。看看這段文字是哪裡來的。照原樣再問，結果一樣。 |
| `busy`<br>429 | 排隊的問題太多了。等前面的答完再試。 |
| `cannot`<br>422 | 回答這個 app 的 AI 做不到這件事。到 AnyOwl 的頁面替這個 app 換一個 AI。<br>→ 問之前先看狀態裡的 `can`。 |
| `daily_limit`<br>429 | 這個 app 今天的次數用完了。半夜歸零。你可以在 AnyOwl 的頁面調高次數。 |
| `no_ai`<br>503 | 你的電腦上還沒有能回答的 AI。到 AnyOwl 的頁面，在 AI 那一頁裝好一個。 |
| `not_allowed`<br>403 | 你沒有允許這個 app 做這件事。可以到 AnyOwl 的頁面，在這個 app 那裡允許。<br>→ 想要這項權限，就帶著 `needs` 再連結一次。 |
| `not_found`<br>404 | 這個已經不在了。請重新開始。<br>→ 問題答完後留 20 分鐘，對話留 60 天，等待連結的請求留 15 分鐘。 |
| `not_linked`<br>401 | 這個 app 沒有連結 AnyOwl。請重新連結。<br>→ token 已經沒有用了：丟掉它，再連結一次。 |
| `not_signed_in`<br>503 | 你的電腦上還沒登入這個 AI。到 AnyOwl 的頁面，在 AI 那一頁登入。 |
| `paused`<br>503 | AnyOwl 暫停中，可能是這個 app，也可能是全部。到 AnyOwl 的頁面按「恢復」。 |
| `share_used_up`<br>429 | 你只讓這個 app 用到方案的一部分，現在到了。方案重新計算後就能繼續。你可以在 AnyOwl 的頁面調高比例。 |
| `stopped`<br>409 | 這個問題被停掉了。還想要答案的話，再問一次。<br>→ 是 app 或使用者停的。 |
| `took_too_long`<br>504 | 回答超過了時間上限。一次問少一點。<br>→ `minutes` 可以給它更多時間。 |

套件自己另外有三個：`not_running`（這台電腦的 AnyOwl 沒有在跑）、`refused`（使用者拒絕）、`computer_off`（使用者沒有任何一台電腦連著這個網站）。
