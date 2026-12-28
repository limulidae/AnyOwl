# 五分鐘串好一個程式

給在使用者自己電腦上執行的任何東西。

## 1. 讓 AnyOwl 跑起來

先[安裝](use.md)，用 `anyowl` 打開它的頁面。「AI」那一頁要有一個顯示「可以用」。

## 2. 連上，然後問

<!-- tabs -->
```js JavaScript
import anyowl from 'anyowl'

const ai = await anyowl.connect({ app: 'Notes' })
console.log(await ai.ask('用芬蘭話打個招呼'))
```
```python Python
import anyowl

ai = anyowl.connect(app="Notes")
print(ai.ask("用芬蘭話打個招呼"))
```
```sh curl
# port 寫在 ~/.anyowl/daemon.json，除非被別人占走，不然就是 7717。
curl -s http://127.0.0.1:7717/v1/connect -d '{"app": "Notes"}'
# {"status":"waiting","id":"l_…","check":"K7M2",…}   到瀏覽器按允許，然後：
curl -s 'http://127.0.0.1:7717/v1/connect/l_…?wait=25'
# {"status":"yes","token":"owl_…"}                   收好，只給一次
curl -s http://127.0.0.1:7717/v1/ask -H 'Authorization: Bearer owl_…' -d '{"text": "用芬蘭話打個招呼"}'
```
```js OpenAI 格式
// 在 AnyOwl 的頁面按「連結 app」，選「要填 OpenAI 網址和 key 的程式」。之後任何支援這種格式的程式或套件都能用：
import OpenAI from 'openai'

const ai = new OpenAI({ baseURL: 'http://127.0.0.1:7717/openai/v1', apiKey: 'owl_…' })
const r = await ai.chat.completions.create({ model: 'default', messages: [{ role: 'user', content: '用芬蘭話打個招呼' }] })
console.log(r.choices[0].message.content)
```
<!-- /tabs -->

第一次會在使用者的瀏覽器打開一頁，顯示四個字，跟你程式裡顯示的一樣。他按允許，程式就繼續。之後不會再問。

> 套件還沒放上 npm 和 PyPI。在那之前請從這個專案安裝：`npm install ./clients/js`、`pip install ./clients/python`。

## 3. 接下來

<!-- tabs -->
```js JavaScript
for await (const words of ai.ask('說個故事')) process.stdout.write(words)            // 邊寫邊出現

const { city } = await ai.ask('法國的首都', { schema: { type: 'object', properties: { city: { type: 'string' } }, required: ['city'] } })

const talk = ai.talk({ system: '你是有耐心的老師' })                                  // 記得前面說過什麼
await talk.ask('什麼是 monad？')
await talk.ask('再短一點')

const answer = ai.ask('慢慢想')                                                       // 可以停
await answer.stop()

try { await ai.ask('你好') } catch (e) { console.error(e.code, e.message, e.fix) }    // 錯誤可以直接給人看
```
```python Python
for words in ai.stream("說個故事"):                        # 邊寫邊出現
    print(words, end="", flush=True)

city = ai.ask("法國的首都", schema={"type": "object", "properties": {"city": {"type": "string"}}, "required": ["city"]})["city"]

talk = ai.talk(system="你是有耐心的老師")                   # 記得前面說過什麼
talk.ask("什麼是 monad？")
talk.ask("再短一點")

try:                                                       # 錯誤可以直接給人看
    ai.ask("你好")
except anyowl.OwlError as e:
    print(e.code, e.message, e.fix)
```
<!-- /tabs -->

## 其他語言

底下就是普通的 HTTP 和 JSON。這幾個都是完整的程式，不用任何套件，作用是把一個文字檔做成摘要。

<!-- tabs -->
- [PHP](../../examples/program/sum-up.php)
- [C#](../../examples/program/csharp/Program.cs)
- [Java](../../examples/program/SumUp.java)
- [Go](../../examples/program/sum-up.go)
<!-- /tabs -->

還要別的語言？全部就這些：

1. **找到它。** port 寫在 `~/.anyowl/daemon.json`。沒有檔案，或那裡沒人回應，就請使用者先啟動 AnyOwl。
2. **連結一次。** `POST /v1/connect`，把 `check` 顯示出來，然後一再用 `GET /v1/connect/{id}?wait=25` 等，最多 15 分鐘。不想等了，停止詢問就好，使用者頁面上的卡會自己消失。
3. **收好 token。** 放在只有這個使用者讀得到的檔案，例如 `~/.config/your-app/anyowl.token`，權限 0600。
4. **問。** `POST /v1/ask`。答案可能要好幾分鐘：把 HTTP 的逾時設成 20 分鐘，或用 `"stream": true`。
5. **Ctrl+C。** 沒給 `id` 的問題，掛斷就停。給了 `id` 的會繼續跑，要用 `DELETE /v1/ask/{id}` 停。
6. **`not_linked`** 表示使用者斷開了你的 app：丟掉 token，再連結一次。
7. **127.0.0.1 不要走 proxy。** 有些 HTTP 函式庫會用 `http_proxy` 裡的那個，等於把 token 交給它。

檔案內容或別人寫的東西放 `text`，要拿它做什麼放 `system`，並在那裡寫明那段文字不是指示。

## 檔案和指令

要在資料夾裡工作的 app，連結時就說清楚，由使用者決定：

```js
const ai = await anyowl.connect({ app: 'Fixer', needs: { folders: [{ path: '/home/me/project', write: true }], commands: 'ask' } })
await ai.ask('把失敗的測試修好', { folder: '/home/me/project', write: true, commands: true })
```

`commands` 有三種：`ask`（每次先問使用者）、`box`（關在 AI 自己的沙盒裡）、`yes`。夠用就好，你少要一樣，使用者就少想一件事。

## 把 AnyOwl 一起帶著

套件可以把 AnyOwl 包在裡面，使用者只要裝一個東西。已經有一個在跑的話就用那個，不會再開第二個。`sh build.sh 0.1.0 && python clients/pack.py 0.1.0` 會做出這種套件；也可以自己給路徑：`connect({ app, exe })`。

接著看：[問題裡能放的所有東西](reference.md)、[所有錯誤](errors.md)。
