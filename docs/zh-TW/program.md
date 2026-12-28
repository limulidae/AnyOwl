# 五分鐘串好一個程式

給在使用者自己電腦上執行的任何東西。

## 1. 讓 ai-porter 跑起來

先[安裝](use.md)，用 `ai-porter` 打開它的頁面。「AI」那一頁要有一個顯示「可以用」。

## 2. 連上，然後問

<!-- tabs -->
```js JavaScript
import porter from 'ai-porter'

const ai = await porter.connect({ app: 'Notes' })
console.log(await ai.ask('用芬蘭話打個招呼'))
```
```python Python
import ai_porter

ai = ai_porter.connect(app="Notes")
print(ai.ask("用芬蘭話打個招呼"))
```
```sh curl
# port 寫在 ~/.ai-porter/daemon.json，除非被別人占走，不然就是 7717。
curl -s http://127.0.0.1:7717/v1/connect -d '{"app": "Notes"}'
# {"status":"waiting","id":"l_…","check":"K7M2",…}   到瀏覽器按允許，然後：
curl -s 'http://127.0.0.1:7717/v1/connect/l_…?wait=25'
# {"status":"yes","token":"aip_…"}                   收好，只給一次
curl -s http://127.0.0.1:7717/v1/ask -H 'Authorization: Bearer aip_…' -d '{"text": "用芬蘭話打個招呼"}'
```
```js OpenAI 格式
// 在 ai-porter 的頁面按「連結 app」，選「要填 OpenAI 網址和 key 的程式」。之後任何講這種格式的程式或套件都能用：
import OpenAI from 'openai'

const ai = new OpenAI({ baseURL: 'http://127.0.0.1:7717/openai/v1', apiKey: 'aip_…' })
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
except ai_porter.PorterError as e:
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

## 檔案和指令

要在資料夾裡工作的 app，連結時就說清楚，由使用者決定：

```js
const ai = await porter.connect({ app: 'Fixer', needs: { folders: [{ path: '/home/me/project', write: true }], commands: 'ask' } })
await ai.ask('把失敗的測試修好', { folder: '/home/me/project', write: true, commands: true })
```

`commands` 有三種：`ask`（每次先問使用者）、`box`（關在 AI 自己的沙盒裡）、`yes`。夠用就好，你少要一樣，使用者就少想一件事。

## 把 ai-porter 一起帶著

套件可以把 ai-porter 包在裡面，使用者只要裝一個東西。已經有一個在跑的話就用那個，不會再開第二個。`sh build.sh 0.1.0 && python clients/pack.py 0.1.0` 會做出這種套件；也可以自己給路徑：`connect({ app, exe })`。

接著看：[問題裡能放的所有東西](reference.md)、[所有錯誤](errors.md)。
