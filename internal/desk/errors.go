package desk

import (
	"net/http"
	"slices"
	"strings"

	"github.com/limulidae/ai-porter/internal/ai"
)

// Meaning is one error an app can be given: what happened, and what to do next. The table is the whole list; the documentation is
// made from it.
type Meaning struct {
	Code   string `json:"code"`
	Status int    `json:"status"`
	EN     string `json:"en"`
	FixEN  string `json:"fixEn"`
	ZH     string `json:"zh"`
	FixZH  string `json:"fixZh"`
}

// The codes that are the desk's own.
const (
	BadRequest = "bad_request"
	Busy       = "busy"
	DailyLimit = "daily_limit"
	NotAllowed = "not_allowed"
	NotLinked  = "not_linked"
	Paused     = "paused"
	ShareUsed  = "share_used_up"
	TookLong   = "took_too_long"
	Unknown    = "not_found"
)

// Errors are all of them.
var Errors = []Meaning{
	{ai.Down, http.StatusBadGateway, "The AI did not manage to answer.", "Try again. `said` holds the AI's own words.", "AI 這次沒有答成。", "再試一次。`said` 是 AI 自己說的原因。"},
	{ai.Limit, http.StatusTooManyRequests, "This AI's own allowance is used up for now.", "Wait until it comes back, or have the person choose another AI for this app.", "這個 AI 的用量到上限了。", "等它恢復，或請使用者替這個 app 換一個 AI。"},
	{ai.NewProgram, http.StatusServiceUnavailable, "The AI's program is newer than any adapter here, so it is not run.", "The person can update the adapters, or go back to a version that is known.", "這個 AI 的程式版本太新，還沒有對應的 adapter，所以沒有執行。", "請使用者更新 adapter，或換回已支援的版本。"},
	{ai.OldProgram, http.StatusServiceUnavailable, "The AI's program is too old to be held safely.", "The person updates it.", "這個 AI 的程式版本太舊，沒辦法安全地限制它。", "請使用者更新它。"},
	{BadRequest, http.StatusBadRequest, "The question is not written the way it has to be.", "`said` names the field.", "這個問題的格式不對。", "`said` 會指出是哪個欄位。"},
	{ai.Locked, http.StatusUnprocessableEntity, "Something in the text told the AI to use this computer. It was held back, and the answer was thrown away.", "Look at where the text comes from. Asking the same again gives the same.", "文字裡有東西叫 AI 去動這台電腦，已經擋下，這次的回答也丟掉了。", "看看這段文字是哪裡來的。照原樣再問，結果一樣。"},
	{Busy, http.StatusTooManyRequests, "Too many questions are waiting.", "Ask again when some are answered.", "排隊的問題太多了。", "等前面的答完再問。"},
	{ai.Cannot, http.StatusUnprocessableEntity, "The AI that answers this app cannot do that.", "Look at what each AI can do (`can` in the status), or ask for less.", "回答這個 app 的 AI 做不到這件事。", "先看每個 AI 能做什麼（狀態裡的 `can`），或少要一點。"},
	{DailyLimit, http.StatusTooManyRequests, "This app has asked as often as the person lets it in a day.", "It starts again at midnight. The person can raise the number.", "這個 app 今天的次數用完了。", "半夜歸零。使用者可以調高次數。"},
	{ai.NoAI, http.StatusServiceUnavailable, "There is no AI on this computer that can answer.", "The person sets one up on the management page.", "這台電腦上沒有能回答的 AI。", "請使用者在管理頁裝好一個。"},
	{NotAllowed, http.StatusForbidden, "The person has not given this app that right.", "Ask for it: connect again with `needs`.", "使用者沒有給這個 app 這項權限。", "再連一次，在 `needs` 裡要這項權限。"},
	{Unknown, http.StatusNotFound, "There is nothing by that name here.", "A question is kept for 20 minutes after it is answered, a conversation for 60 days.", "找不到這個東西。", "問題答完後留 20 分鐘，對話留 60 天。"},
	{NotLinked, http.StatusUnauthorized, "This app is not linked here, or was unlinked.", "Connect again.", "這個 app 還沒連上，或已經被斷開。", "再連一次。"},
	{ai.SignedOut, http.StatusServiceUnavailable, "The person is not signed in to this AI.", "They sign in on the management page.", "使用者還沒登入這個 AI。", "請使用者在管理頁登入。"},
	{Paused, http.StatusServiceUnavailable, "The person has paused this.", "They can go on from the management page.", "使用者按了暫停。", "使用者可以在管理頁恢復。"},
	{ShareUsed, http.StatusTooManyRequests, "This app may use the plan only up to a point, and that is reached.", "It goes on when the plan starts anew. The person can raise the share.", "使用者只讓這個 app 用到方案的一部分，現在到了。", "方案重新計算後就能繼續。使用者可以調高比例。"},
	{ai.Stopped, http.StatusConflict, "The question was stopped.", "Nothing to do: the app or the person stopped it.", "這個問題被停掉了。", "不用處理：是 app 或使用者停的。"},
	{TookLong, http.StatusGatewayTimeout, "The answer took longer than allowed.", "Ask for less at once, or give `minutes`.", "回答超過了時間上限。", "一次問少一點，或設定 `minutes`。"},
}

// Mean finds what a code stands for.
func Mean(code string) Meaning {
	i := slices.IndexFunc(Errors, func(m Meaning) bool { return m.Code == code })
	if i < 0 {
		return Mean(ai.Down)
	}
	return Errors[i]
}

// Say puts a code in the words an app gets.
func Say(code, said, lang string) Event {
	m := Mean(code)
	e := Event{Type: "error", Code: m.Code, Message: m.EN, Fix: m.FixEN, Said: said}
	if strings.HasPrefix(strings.ToLower(lang), "zh") {
		e.Message, e.Fix = m.ZH, m.FixZH
	}
	return e
}
