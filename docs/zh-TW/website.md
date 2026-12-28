# 五分鐘串好一個網站

你的伺服器開一個 WebSocket 網址，每個人電腦上的 AnyOwl 會連過來等問題。使用者家裡不用開任何 port。

## 1. 把門打開

<!-- tabs -->
```js Node
import { owlSite } from 'anyowl/site'

const owl = owlSite({ app: '你的網站', url: 'https://your.site/owl' })
server.on('upgrade', (req, socket, head) => owl.upgrade(req, socket, head) || socket.destroy())
```
```python Python
from anyowl.site import OwlSite
from starlette.routing import WebSocketRoute

owl = OwlSite(app="你的網站", url="https://your.site/owl")
app.router.routes.append(WebSocketRoute("/owl", owl))  # FastAPI、Starlette；owl 就是普通的 ASGI app
```
- [不用套件，全部就這些](../../examples/smallest-site/server.js)
<!-- /tabs -->

## 2. 放一個按鈕

替登入中的人產生一組碼，做成連結：

<!-- tabs -->
```js Node
const { open, check } = await owl.link('mei')     // 你怎麼稱呼這個帳號
// <a href="${open}">用我自己的 AI</a>  核對碼：<b>${check}</b>
```
```python Python
link = await owl.link("mei")                      # 你怎麼稱呼這個帳號
# <a href="{link['open']}">用我自己的 AI</a>  核對碼：<b>{link['check']}</b>
```
<!-- /tabs -->

按下去，他電腦上的 AnyOwl 就會打開，顯示同樣的四個字、這是誰的帳號、你想要什麼。沒裝 AnyOwl 的電腦按了不會有反應，所以請在按鈕旁邊寫哪裡可以裝。

## 3. 問

<!-- tabs -->
```js Node
for await (const words of owl.ai('mei').ask('你好')) res.write(words)
```
```python Python
async for words in owl.ai("mei").stream("你好"):
    ...
```
<!-- /tabs -->

想先看看效果：`anyowl demo` 是內附的小聊天網站，按幾下就連好。

## 可以整個抄走的網站

同一個小聊天網站，每種語言各一份，什麼都沒省略：按鈕、邊寫邊出現、停止、斷線之後接著答。

<!-- tabs -->
- [Node](../../examples/chat-site/server.js)
- [Python](../../examples/python-site/server.py)
- [PHP](../../examples/php-site/server.php)
- [C#](../../examples/csharp-site/Program.cs)
- [Java](../../examples/java-site/Server.java)
- [Go](../../examples/go-site/main.go)
<!-- /tabs -->

## 上線之前

- **把連結存起來。** 沒有給 `store` 的話，伺服器一重新啟動，連結就都不見了。store 就是兩張表上的六個小函式，上面的 Python 網站有一份用 SQL 寫的可以抄。只存它給你的摘要，絕對不要存 token。
- **答到一半伺服器重新啟動。** 套件不會記得還有哪些問題沒答完。不能掉的問題，請用你自己的 `id` 存起來，伺服器回來後用同一個 `id` 再問一次：AnyOwl 會給同一個答案，不會再問 AI 第二次。
- **停止。** Node 用 `answer.stop()`；Python 離開迴圈，或取消那個 task。從另一個請求，或重新啟動之後：`owl.stop(account, id)`。
- **換電腦。** 使用者的電腦離線一段時間後，要讓他找得到那個按鈕，舊的那台可能不會回來了。
- **離開。** `owl.unlink(account)` 會忘掉這個人所有的電腦。
- **Python：** 只裝 `uvicorn` 不會有 WebSocket，請加上 `websockets`。

## 做對了嗎

`anyowl check-site https://your.site/owl 碼` 會扮演一台電腦：連結、答到一半斷線、停止、斷開，然後告訴你網站哪裡做錯。它叫你問的時候，要有人在網站上問。也可以交給一個指令，用那個人的身分去問並印出答案：

```sh
anyowl check-site http://127.0.0.1:8000/owl 碼 --ask "curl -sN -b session=… http://127.0.0.1:8000/ask -d 'Hello'"
```

要停的時候，它會像按 Ctrl+C 一樣中斷那個指令。如果你的網站是用另一個請求來停，請用 `--stop` 給它。

## 你的網站在哪裡跑 <!-- where-your-site-runs -->

這條連線會開好幾個小時，所以伺服器必須是一直活著的程式：容器、虛擬主機，或 Railway、Render、Fly 這類主機。跑幾秒或幾分鐘就結束的 function 自己撐不住這條線。有些主機每隔幾分鐘會切斷所有連線，這沒關係：AnyOwl 幾秒內就會再連上，答案不會掉。

伺服器有好幾個行程時，連線在其中一個，問題可能從另一個來。請給套件一個 `bus`（例如 Redis 的 publish/subscribe）和一個 `store`（你的資料庫）。

中間沒有轉送用的伺服器。好處是一切只在你和使用者之間；代價是，沒有能開著 WebSocket 的伺服器，這個網站今天就連不了。

## 要小心的事

- 答案來自使用者自己的電腦，請當成他自己打的字：當文字顯示，不要拿來評分、給權限或計費。
- 電腦關著就照實說。等 75 秒之後，套件會給 `computer_off` 這個代碼；從來沒連過的人會馬上拿到 `not_linked`。
- 對外公開的網站，請先看[各家公司怎麼寫](ways.md)自己的方案。

接著看：[協定和每一種訊息](reference.md#the-door-of-a-website)。
