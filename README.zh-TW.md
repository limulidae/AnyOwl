<img src="internal/web/page/icon.svg" width="56" alt="">

# AnyOwl

**只借出 AI，其他一概不給。**

有了 AnyOwl，任何 app 或網站都能由使用者自己的 AI 來回答：他付費的 Claude 或 ChatGPT 方案、他的 API key，或他電腦上的開源模型。它是一個在背景執行的小程式，瀏覽器裡有一個頁面，由使用者決定誰能用什麼。

[English](README.md) · [文件](docs/zh-TW/index.md) · [安裝](#安裝) · [串接你的 app](#串接你的-app)

![管理頁面：每個 app 能用什麼、今天問了幾次](docs/images/page.zh-TW.jpg)

## 給使用者

- **由你的 AI 在你的電腦上回答。** 執行的是原封不動的 Claude Code 和 Codex，用你在裡面的登入。AnyOwl 從不讀那份登入。
- **app 拿到的是文字。** 搜尋網路、某個資料夾、執行指令，由你一個一個 app 決定。網站永遠拿不到資料夾和指令。
- **用多少由你定。** 一天幾個問題、幾個 token，或方案要留多少給自己。
- **什麼都看得到。** 每個問題、做了什麼、用了多少。按一下就停，按一下就斷開。

## 給開發者

```js
import anyowl from 'anyowl'

const ai = await anyowl.connect({ app: 'Notes' })
console.log(await ai.ask('用芬蘭話打個招呼'))
```

（套件還沒放上 npm，請先用 `npm install ./clients/js` 從這個專案安裝。）

你不用付 AI 的錢，也不用保管 key。不管哪個 AI 回答，問的方式都一樣：邊寫邊出現、停止、接著聊、照 schema 給 JSON、看圖片，使用者允許的話還能在資料夾裡工作。

- 任何語言都行：底下是普通的 HTTP 和 JSON；網站則是你自己伺服器上的一個 WebSocket。JavaScript 和 Python 有套件，PHP、C#、Java、Go 有不用套件的[完整範例](examples)。
- 已經支援 OpenAI 格式的程式，只要填網址和 key。
- [協定](docs/zh-TW/reference.md)全部寫成文件，附測試對話，不看這裡的程式碼也能做出任何一邊。

## 安裝

> 目前還沒有正式釋出，請先這樣裝：`git clone https://github.com/limulidae/AnyOwl && cd AnyOwl && go build -o anyowl . && ./anyowl install`（需要 Go 1.24）。下面兩行等釋出後才能用。

```powershell
irm https://raw.githubusercontent.com/limulidae/AnyOwl/main/install.ps1 | iex    # Windows
```
```sh
curl -fsSL https://raw.githubusercontent.com/limulidae/AnyOwl/main/install.sh | sh    # Mac 和 Linux
```

一個大約 10 MB 的檔案，不需要系統管理員，也不用裝別的。`anyowl uninstall` 就能移除。[更多](docs/zh-TW/use.md)

## 串接你的 app

- [五分鐘串好一個網站](docs/zh-TW/website.md)
- [五分鐘串好一個程式](docs/zh-TW/program.md)
- [讓寫程式的 AI 替你串](docs/zh-TW/agents.md)

想先看看：`anyowl demo` 會打開一個小聊天網站，按幾下就連好。

## 支援哪些 AI

| | |
| --- | --- |
| 付費方案，透過官方的程式 | Claude Code、Codex、OpenCode |
| 電腦上的開源模型 | Ollama、LM Studio、llama.cpp、vLLM 等 |
| API key | Claude、OpenAI、Gemini、Mistral、DeepSeek、Grok、OpenRouter 等，或任何支援 OpenAI 格式的網址 |

只走正門：公司自己提供、有文件說明、讓其他程式使用的方式。明文禁止的就沒有 adapter。[各種管道](docs/zh-TW/ways.md)都附上那家公司的規定，以及有沒有試過；大部分的 API key 還沒有。

**要做公開網站，請先看規定。** 你可以用自己的方案，在自己的電腦上執行官方程式。但 Anthropic 不允許開發者把請求轉走使用者的方案，OpenAI 則建議自動化用 API key。自己用、朋友用之外，請先問過那家公司。

一個 AI 就是一個 JSON 檔，[加一個](adapters/README.md)不用碰程式碼。

## 先知道這些

- 電腦要開著。關著就沒有答案，app 會收到清楚的訊息。
- 中間沒有別人的伺服器，也沒有轉送。網站需要一台能一直開著 WebSocket 的伺服器。
- 它還很新。用各家的正式程式在 Windows、Mac、Linux 上測過，AI 公司那一端是模擬的，還沒有用真的帳號長時間跑過。[它擋住什麼、擋不住什麼](docs/zh-TW/safety.md)

[貢獻](CONTRIBUTING.md) · [回報漏洞](SECURITY.md) · [MIT](LICENSE)
