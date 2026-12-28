# owl 協定，第 1 版

任何 app 都能用同一種方式，由使用者自己的 AI 來回答。協定的全部都在 `spec` 資料夾：不看 AnyOwl 的程式碼，也能讀懂，也能自己寫出任何一邊。以英文版為準。

- `README.md`：這份文件
- `http.openapi.json`：本機的門，給產生程式碼的工具用
- `messages.schema.json`：每一種訊息和事件的 JSON Schema
- `errors.json`：每個錯誤的意思和處理方式
- `cases/`：每個實作都要答對的對話

有兩邊。**owl** 是使用者電腦上的程式，由它執行使用者的 AI，並讓每個 app 只做使用者允許的事。**app** 只負責問，永遠不知道答案背後是哪個帳號、key 或登入。

門有兩扇，問的方式只有一種。

```
同一台電腦上的程式                      網站

  app ──── HTTP ────▶ owl             網站 ◀──── WebSocket ──── owl
     127.0.0.1:7717                       wss://your.site/owl
```

程式去找 owl。網站則反過來：網站有一個 WebSocket 網址，使用者電腦上的 owl 連出去。家裡不用開 port，中間也沒有別人。

## 問 <!-- asking -->

兩扇門收的問題是同一種 JSON。

| 欄位 | | |
| --- | --- | --- |
| `text` | 文字 | 要問什麼。唯一必填的欄位。 |
| `id` | 文字 | 你替這個問題取的名字：英數字和 `. : _ -`，最長 80。用同一個 `id` 再問，就是同一個問題，只會回答一次。走 WebSocket 必填。走 HTTP 不填的話，掛斷就等於停止。 |
| `system` | 文字 | AI 是誰、要做什麼。指示放這裡，別人的話放 `text`。 |
| `schema` | 物件 | JSON Schema。答案會是一個符合它的 JSON 值，放在 `json`；不符合的話是錯誤 `ai_failed`。 |
| `images` | 清單 | `{"type": "image/png", "data": "<base64>"}` |
| `web` | 是否 | 可以搜尋網路。需要這項權限。 |
| `remember` | 是否 | 留成一段對話，答案會帶 `conversation`。跟 `after` 一起給時沒有作用。 |
| `after` | 文字 | 接著那段對話往下問。答案會帶回同一個名字。 |
| `folder` | 文字 | 在這個資料夾工作：owl 那台電腦上的完整路徑。需要這項權限。網站永遠不行。 |
| `write` | 是否 | 可以改資料夾裡的檔案。 |
| `commands` | 是否 | 可以執行指令，範圍由使用者決定：先問過、關在沙盒裡、或自由執行。 |
| `effort` | 文字 | `low`、`medium` 或 `high`。只是希望；沒有這種設定的 AI 不會照做。 |
| `ai`、`model` | 文字 | 希望由哪個 AI 或哪個模型回答。使用者自己的選擇優先，每個問題都要錢的 AI 不會因為你希望就被選用。最好不要填：說你需要什麼，不要指定品牌。 |
| `minutes` | 數字 | 最多花幾分鐘，1 到 240，平常是 20。等使用者的時間不算。 |
| `title` | 文字 | 使用者在清單上看到的標題。沒有就用 `text` 的開頭。 |
| `private` | 是否 | 內容不留在使用者的紀錄裡，但問過這件事還是會列出來。 |
| `lang` | 文字 | 錯誤訊息的語言：`en` 或 `zh-TW`。 |
| `seen` | 數字 | 斷線後再問時用：最後收到的那個事件的 `n`。 |

## 得到回答 <!-- being-answered -->

過程用事件來說。每個事件都帶問題的 `id` 和每次加一的 `n`。最後一個一定是 `done` 或 `error`。

| `type` | |
| --- | --- |
| `start` | 由誰回答：`ai`、`name`、`model` |
| `text` | 接下來的文字，在 `text`。有些 AI 只會一次給全部：看 `can.stream`。 |
| `doing` | 它在資料夾或網路上做了一件事：`what`、`ok` |
| `waiting` | 正在問使用者：`what` |
| `moving` | 第一個 AI 還沒開口用量就到上限，而使用者允許由另一個接手：`ai`、`name` |
| `done` | `text`；有給 schema 時還有 `json`；`ai`、`name`、`model`、`ms`；`conversation`；`did` 是它做過的事，每件有 `tool`、`what`、`ok`；`used` 是花掉的 token（`in`、`out`），AI 有說才有 |
| `error` | `code`、`message`、`fix`，有時有 `said`，說明到底哪裡不對。AI 公司自己的原話只給同一台電腦上的程式，因為裡面可能有帳號。還沒開始就被拒絕的，`n` 是 0。 |

`message` 說發生了什麼，`fix` 說接下來怎麼辦，兩個都是寫給使用這個 app 的人看的。程式請看 `code`，全部列在 `errors.json`。

`text` 事件是答案的搶先看，算數的是 `done` 的 `text`：那是完整的答案，頭尾沒有空白。兩個顯示一個就好，不要都顯示。

答案會保留 20 分鐘。斷線時問題會繼續跑，要結束請停止它；只有走 HTTP 又沒給 `id` 的，掛斷就結束。用同一個 `id` 加上 `seen` 再問，就會拿到剩下的。只有 owl 自己重新啟動過，問題才會重問一次，這時 `n` 從 1 開始；所以收到 `done` 或 `error` 時，不管 `n` 是多少都要收下。

## AI 做得到什麼 <!-- what-an-ai-can-do -->

問之前先看：`status` 會依順序列出能回答這個 app 的 AI，由第一個 `ready` 的回答。網站只會知道 `ready` 的那些；同一台電腦上的程式還會看到其他有裝的。

```json
{ "id": "claude", "name": "Claude Code", "way": "subscription", "ready": true,
  "can": { "stream": true, "images": true, "web": false, "continue": true },
  "models": [ { "id": "opus", "name": "Opus" } ] }
```

AI 做不到的事會用 `cannot` 拒絕，絕不會悄悄略過。

## 本機的門 <!-- the-local-door -->

普通的 HTTP，網址是 `http://127.0.0.1`，port 寫在使用者家目錄 `.anyowl` 資料夾（或 `ANYOWL_HOME` 指定的資料夾）的 `daemon.json`：`{"port": 7717, "secret": "…"}`。owl 在跑的時候檔案才在，停了就消失。沒有檔案，或那個 port 沒人回應，就是沒在跑：直接告訴使用者，不要去試別的 port。通常是 7717。

`GET /v1` 對誰都回答 `{"name": "anyowl", "version", "protocol"}`。加上 `?prove=<隨機文字>`，就會多一個 `proof`：用 `secret` 對那段文字算的 HMAC-SHA256，十六進位。只有使用者自己的 owl 說得出來；電腦有好幾個人在用時，送 token 之前先核對。

不管哪裡出錯，都會回一個跟 `error` 事件一樣的 JSON 物件，要求串流的時候也是。收到 401 和 `not_linked`，表示 token 已經沒用，請重新連結。

從網頁來的請求（帶 `Origin`）一律拒絕。

### 連結，一次就好 <!-- 1-connect-once -->

```
POST /v1/connect
{ "app": "Notes", "about": "Sums up your notes", "needs": { "web": true } }

202 { "status": "waiting", "id": "l_…", "check": "K7M2", "opened": true, "open": "http://127.0.0.1:7717/" }
```

owl 會在使用者的瀏覽器打開自己的頁面。請把 `check` 顯示給他看，頁面上會有同樣的四個字。`opened` 是 false 表示這台電腦沒有螢幕，請他自己打開 `open` 那個網址。然後等：

```
GET /v1/connect/l_…?wait=25

200 { "status": "waiting" }        再問一次
200 { "status": "yes", "token": "owl_…" }
200 { "status": "no" }
```

等待連結的請求會留 15 分鐘；如果沒有人再來問結果，只留 2 分鐘。問一個已經不在的請求會得到 `not_found`。

token 只給一次。放在只有這個使用者讀得到的地方，之後每次都帶著：`Authorization: Bearer owl_…`。

`needs` 是你想要的，使用者可以少給；`status` 會說他給了什麼。

| `needs` | |
| --- | --- |
| `web` | 搜尋網路 |
| `folders` | `[{ "path": "/home/me/project", "write": true }]` |
| `commands` | `ask`、`box`（關在沙盒裡）或 `yes` |
| `daily` | 一天幾個問題 |

之後要更多權限，帶著 token 再連結一次。

### 問 <!-- 2-ask -->

```
POST /v1/ask
{ "text": "Say hello" }

200 { "type": "done", "id": "q_…", "text": "Hello!", "ai": "claude", … }
```

加上 `"stream": true`，答案會是一行一個事件（`application/x-ndjson`），發生什麼就送什麼。

| | |
| --- | --- |
| `GET /v1/status` | `ready`、`paused`、`left`（今天還能問幾個）、`rights`（使用者有設的話，還有 `share`：可以用到方案的百分之幾；`tokens`：一天幾個）、`ai` |
| `GET /v1/ask/{id}?stream=1&seen=4` | 之前問過的問題 |
| `DELETE /v1/ask/{id}` | 停止。等它的一切都不再執行才會回應。比問題先到的停止也算數。 |
| `POST /v1/stop` | 停掉這個 app 所有的問題 |
| `DELETE /v1/conversations/{id}` | 忘掉一段對話 |
| `DELETE /v1/connection` | 斷開這個 app |

### 給支援 OpenAI 格式的程式 <!-- the-door-for-programs-that-speak-openais-format -->

網址填 `http://127.0.0.1:7717/openai/v1`，key 填這個 app 的 token；使用者可以在自己的頁面產生這種 key。有 `chat/completions`（也能串流）和 `models`。模型填 `default` 表示由使用者決定，`claude` 或 `claude/opus` 是一種希望。tools 和 functions 會用 `cannot` 拒絕。

## 網站的門 <!-- the-door-of-a-website -->

一個 WebSocket 網址，沒有特別說就是 `/owl`。每則訊息是一個帶 `type` 的 JSON 物件，由 owl 先開口。

網站最少要做的就是這些。`line` 是一條連線，`say` 把一個物件用 JSON 送出去，三個 map 代表你的資料庫。

```js
line.on('message', data => {
  const m = JSON.parse(data)
  if (m.code) {                                    // 第一次，帶著你頁面上顯示的碼。
    account = codes.get(m.code)
    codes.delete(m.code)
    say(account ? { type: 'who', app: 'My site', account } : { type: 'refused' })
  } else if (m.type === 'agree') {                 // 使用者按了允許。
    const token = randomBytes(32).toString('hex')
    tokens.set(token, account)
    say({ type: 'linked', token })
  } else if (m.type === 'hello') {                 // 之後每一次。
    account = tokens.get(m.token)
    say({ type: account ? 'welcome' : 'refused' })
    if (account) lines.set(account, say)
  } else if (m.type === 'text') show(m.id, m.text) // 你說了 { type: 'ask', id, text } 之後的回答。
})
```

`examples/smallest-site` 就是這樣，可以直接跑。真正的網站還要在重新啟動後記得資料、在斷線後接著答，底下就在說怎麼做。

### 連結，一次就好 <!-- 1-link-once -->

替登入中的人產生一組碼：至少 8 個英數字，只能用一次，十分鐘內有效。然後放一個按鈕連到

```
anyowl://link?site=https%3A%2F%2Fyour.site%2Fowl&code=K7M2PQRS
```

網址請用 `https://` 開頭。只要電腦有裝 owl，不管有沒有在跑都會打開。沒裝的電腦按了不會有反應，所以請在旁邊寫哪裡可以裝。owl 正在跑的時候，這個網址的效果一樣；瀏覽器不會先問，所以由 owl 來問：

```
http://127.0.0.1:7717/connect#site=https%3A%2F%2Fyour.site%2Fowl&code=K7M2PQRS
```

也可以請他輸入 `anyowl link your.site K7M2PQRS`。

把碼的前四個字大大地顯示在按鈕旁邊。使用者按允許之前，owl 也會顯示這四個字。兩邊一樣，才表示是你的頁面在問，而不是有人丟了一個連結給他。

```
owl    ▶ { "type": "hello", "protocol": 1, "version": "…", "code": "K7M2PQRS" }
網站   ▶ { "type": "who", "app": "Your site", "account": "mei@example.com", "about": "…", "needs": { "web": true } }
           使用者看到這是誰的帳號，按了允許
owl    ▶ { "type": "agree", "computer": "Mei's laptop" }
網站   ▶ { "type": "linked", "token": "…" }
```

token 由你產生：隨機、至少 32 個字。只保存它的 SHA-256 和所屬的帳號。owl 收到 `linked` 後會掛斷，再帶著 token 連過來。

碼在帶著它的 `hello` 到達時就算用掉，不管後來怎樣。碼不對、用過或過期，回 `{ "type": "refused" }`，然後由你關掉連線；每一次 `refused` 之後都是這樣。`who` 和 `agree` 之間使用者在考慮，最多 15 分鐘。他拒絕的話，連線就直接斷掉。

### 之後每一次 <!-- 2-every-time -->

```
owl    ▶ { "type": "hello", "protocol": 1, "version": "…", "token": "…" }
網站   ▶ { "type": "welcome" }                    不認得這個 token 就回 { "type": "refused" }
owl    ▶ { "type": "status", "ready": true, "paused": false, "left": 300, "ai": [ … ] }      有變化就再說一次
```

接著就可以問，過程都會說。

```
網站   ▶ { "type": "ask", "id": "q1", "text": "Say hello" }
owl    ▶ { "type": "start", "id": "q1", "n": 1, … }
owl    ▶ { "type": "text", "id": "q1", "n": 2, "text": "Hel" }
owl    ▶ { "type": "done", "id": "q1", "n": 3, "text": "Hello!", … }
```

| 網站說 | |
| --- | --- |
| `ask` | 一個問題，一定要有 `id` |
| `stop` | `{ "id" }` 停止。最後一個事件會是 `error`，代碼 `stopped`。剛好斷線的話，等下一次 `welcome` 之後再說，不用先重問。從沒來過的問題，停止不會有回應，但問題之後來了也算數。 |
| `forget` | `{ "id" }` 忘掉一段對話 |
| `ping` | 會回 `pong` |
| `bye` | 斷開，永久的 |

使用者斷開網站時，owl 也會說 `bye`，請丟掉它的 token。聽到 `bye` 的一方關掉連線。`refused` 和 `bye` 都是永久的：使用者重新連結之前，owl 不會再來。只是暫時有狀況的話，關掉連線就好。

### 斷線的時候 <!-- when-the-line-breaks -->

一定會斷：筆電會睡著，伺服器會換掉，有些主機每幾分鐘就切斷所有連線。owl 會自己在幾秒內回來，狀況久了最多隔一分鐘。

- 還沒有 `done` 或 `error` 的問題要留著。下一次 `welcome` 之後，用同一個 `id` 加上 `seen` 再問。中間答完的部分會馬上送到，AI 不會被問第二次。
- 剛才還在的電腦，至少等 75 秒再跟人說它關機了。
- 一台都沒回來時，用你自己的話告訴使用者；代碼 `computer_off` 留給你用。
- owl 每 25 秒送一次 WebSocket ping。你的函式庫看不到 ping 的話，就用同樣的間隔送 `ping`，改數 `pong`。70 秒什麼都沒收到，兩邊都當作斷線。

### 好幾台電腦 <!-- several-computers -->

一個帳號可以連好幾台。問最後連上而且 `ready` 的那台。問題會留在被問的那台電腦；只有它一個事件都還沒送時，才能改問另一台。對話只存在開始的那台電腦上：請問那一台，或重新開始。都沒有 `ready` 時，還是問最後連上的那台，它的錯誤會說原因。

### 規則 <!-- rules -->

- 十秒內回應 `hello`；一開口就說別的，直接關掉。
- 問題只給提問那個帳號的電腦；事件只收這台電腦被問過的問題。
- 一則訊息最大 32 MB。要回應 WebSocket 的 `ping`，自己送的不用 mask：owl 才是 client。
- 只能用 `wss://`。`ws://` 只能連到同一台電腦，開發用。
- 答案來自使用者自己的電腦，請當成他自己打得出來的東西：當文字顯示，不要拿來評分、給權限或計費。
- 網站永遠拿不到資料夾和指令，也不能要求。

## 版本 <!-- versions -->

只有 app 依賴的東西改變或消失時，`protocol` 才會加一。新的欄位和事件隨時可能出現，不認得的請略過。owl 會在 `hello` 說它會的最新版本，舊版本也繼續會：用你懂的那一版回答就好。
