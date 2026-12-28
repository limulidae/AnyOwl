# 使用 AnyOwl

AnyOwl 把你的 AI 借給你選的 app。它在背景執行，瀏覽器裡有一個頁面，所有事都在那裡決定。

## 安裝

<!-- tabs -->
```powershell Windows
irm https://raw.githubusercontent.com/limulidae/AnyOwl/main/install.ps1 | iex
```
```sh Mac 和 Linux
curl -fsSL https://raw.githubusercontent.com/limulidae/AnyOwl/main/install.sh | sh
```
<!-- /tabs -->

> 目前還沒有正式釋出，所以這兩行今天抓不到東西。有 Go 1.24 的話可以自己建：`git clone https://github.com/limulidae/AnyOwl && cd AnyOwl && go build -o anyowl . && ./anyowl install`

不需要系統管理員。它在你自己的資料夾放一個程式，讓它在登入時啟動，然後打開頁面。以後要更新，再執行同一行就好，連結過的都還在。

## 設定 AI

打開頁面（`anyowl`），到 **AI**。

- **你已經付費的方案。** 電腦上的 Claude Code 或 Codex 會自己找到。沒裝的話，頁面會顯示官方的安裝指令，在你看得到的視窗裡執行。登入也在那裡，AnyOwl 看不到。
- **開源模型。** 打開 Ollama、LM Studio、llama.cpp、vLLM 等等，它會找到。
- **API key。** 選公司，貼上 key。它只存在這台電腦，只送給那家公司。

按**測試：說聲哈囉**，會真的從頭到尾問一次。

## 連結 app

- **網站：** 按網站上的 AnyOwl 按鈕。你的頁面會出現一張卡，上面有四個字，網站那邊要一樣。
- **程式：** 直接打開它，它會自己來問。
- **要填 OpenAI 網址和 key 的程式：** 按「連結 app」，取個名字，把那兩個貼進它的設定。

允許了什麼都寫在卡上，之後按那個 app 的那一列隨時能改。你設的上限是你的，app 沒辦法用要求的方式拿掉。

## 它會留下什麼

AnyOwl 留的東西都在你家目錄的 `.anyowl` 資料夾。連結過的程式各自保管自己的 token；Claude Code、Codex 這些程式可能有自己的紀錄，跟你自己用的時候一樣。問過的紀錄在你的電腦上留 14 天，可以清掉，也可以設成完全不留內容。

它不會跟任何人說你怎麼用。它只連你連結的網站、你設定的 AI 公司；另外每天看一次有沒有新的 adapter，這個可以關。

## 沒有螢幕的伺服器

```sh
anyowl page
# http://127.0.0.1:7717/#ticket=…
```

在你自己的電腦上先打開一條通道，再開它印出來的網址：

```sh
ssh -L 7717:127.0.0.1:7717 you@server
```

在 Linux 上，你登出之後它會停，除非執行過一次 `loginctl enable-linger`。

## 兩台電腦

兩台都連到同一個網站的同一個帳號。最後連上而且可以用的那台回答，它不在了就換另一台接下一個問題。

## 指令

```
anyowl                    打開頁面
anyowl status             什麼在跑、連了什麼
anyowl check claude       用三個短問題試一個 AI
anyowl link 網站 碼       自己手動連結網站
anyowl demo               試用的小聊天網站
anyowl stop | start | restart
anyowl uninstall          移除（加 --all 連同連結過的資料一起刪）
```
