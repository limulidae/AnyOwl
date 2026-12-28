# 五分鐘串好一個網站

你的伺服器開一個 WebSocket 網址，每個人電腦上的 ai-porter 會連過來等問題。使用者家裡不用開任何 port。

## 1. 把門打開

<!-- tabs -->
```js Node
import { porterSite } from 'ai-porter/site'

const porter = porterSite({ app: '你的網站', url: 'https://your.site/porter' })
server.on('upgrade', (req, socket, head) => porter.upgrade(req, socket, head) || socket.destroy())
```
```python Python
from ai_porter.site import PorterSite
from starlette.routing import WebSocketRoute

porter = PorterSite(app="你的網站", url="https://your.site/porter")
app.router.routes.append(WebSocketRoute("/porter", porter))  # FastAPI、Starlette；porter 就是普通的 ASGI app
```
- [不用套件，全部就這些](../../examples/smallest-site/server.js)
<!-- /tabs -->

## 2. 放一個按鈕

替登入中的人產生一組碼，做成連結：

<!-- tabs -->
```js Node
const { open, check } = await porter.link('mei')     // 你怎麼稱呼這個帳號
// <a href="${open}">用我自己的 AI</a>  核對碼：<b>${check}</b>
```
```python Python
link = await porter.link("mei")                      # 你怎麼稱呼這個帳號
# <a href="{link['open']}">用我自己的 AI</a>  核對碼：<b>{link['check']}</b>
```
<!-- /tabs -->

按下去，他電腦上的 ai-porter 就會打開，顯示同樣的四個字、這是誰的帳號、你想要什麼。沒裝 ai-porter 的電腦按了不會有反應，所以請在按鈕旁邊寫哪裡可以裝。

## 3. 問

<!-- tabs -->
```js Node
for await (const words of porter.ai('mei').ask('你好')) res.write(words)
```
```python Python
async for words in porter.ai("mei").stream("你好"):
    ...
```
<!-- /tabs -->

想先看看效果：`ai-porter demo` 是內附的小聊天網站，按一下就連好。

## 可以整個抄走的網站

同一個小聊天網站，每種語言各一份，什麼都沒省略：按鈕、邊寫邊出現、停止、斷線之後接著答。

<!-- tabs -->
- [Node](../../examples/chat-site/server.js)
- [PHP](../../examples/php-site/server.php)
- [C#](../../examples/csharp-site/Program.cs)
- [Java](../../examples/java-site/Server.java)
- [Go](../../examples/go-site/main.go)
<!-- /tabs -->

## 做對了嗎

`ai-porter check-site https://your.site/porter 碼` 會扮演一台電腦：連結、答到一半斷線、停止、斷開，然後告訴你網站哪裡做錯。

## 你的網站在哪裡跑 <!-- where-your-site-runs -->

這條連線會開好幾個小時，所以伺服器必須是一直活著的程式：容器、虛擬主機，或 Railway、Render、Fly 這類主機。跑幾秒或幾分鐘就結束的 function 自己撐不住這條線。有些主機每隔幾分鐘會切斷所有連線，這沒關係：ai-porter 幾秒內就會再連上，答案不會掉。

伺服器有好幾個行程時，連線在其中一個，問題可能從另一個來。請給套件一個 `bus`（例如 Redis 的 publish/subscribe）和一個 `store`（你的資料庫）。

中間沒有轉送用的伺服器。好處是一切只在你和使用者之間；代價是，沒有能開著 WebSocket 的伺服器，這個網站今天就連不了。

## 要小心的事

- 答案來自使用者自己的電腦，請當成他自己打的字：當文字顯示，不要拿來評分、給權限或計費。
- 電腦關著就照實說。等 75 秒之後，套件會給 `computer_off` 這個代碼。
- 對外公開的網站，請先看[各家公司怎麼寫](ways.md)自己的方案。

接著看：[協定和每一種訊息](reference.md#the-door-of-a-website)。
