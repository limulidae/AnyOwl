# 用 AI 寫程式的話

在你 app 的資料夾裡，把這段貼給 Claude Code、Codex、Cursor 或你用的那個：

```text
把這個 app 串上 ai-porter，讓它由使用者自己的 AI 來回答。

先讀 https://raw.githubusercontent.com/limulidae/ai-porter/main/llms.txt 。裡面會說接著讀哪一頁：網站一頁，在使用者自己電腦上跑的程式一頁。先判斷這個 app 是哪一種。

- JavaScript 或 Python 用套件；其他語言照那個語言的範例抄，行為要一樣。
- 收在自己的一個小模組後面，app 的其他地方只呼叫「問」。
- 錯誤的 `message` 和 `fix` 照原樣給使用者看。
- 除非這個 app 沒有就做不到，不要跟使用者要資料夾、指令或網路。
- 如果是網站：資料庫只存 token 的 SHA-256，不存 token；帳號用我們自己的登入；做完執行 `ai-porter check-site`，把它找到的問題修好。
- 如果是程式：對著 `ai-porter` 真的跑一次，把得到的答案給我看。

最後告訴我你改了什麼、還有什麼要我自己做。
```

[llms.txt](https://raw.githubusercontent.com/limulidae/ai-porter/main/llms.txt) 是給機器看的一頁版文件。
