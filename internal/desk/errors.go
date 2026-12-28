package desk

import (
	"net/http"
	"slices"
	"strings"

	"github.com/limulidae/AnyOwl/internal/ai"
)

// Meaning is one error an app can be given: what happened, and what to do next, in words for the person who uses the app. Dev is for
// whoever makes the app, and stands only in the documentation, which is made from this table.
type Meaning struct {
	Code   string `json:"code"`
	Status int    `json:"status"`
	EN     string `json:"en"`
	FixEN  string `json:"fixEn"`
	DevEN  string `json:"devEn,omitempty"`
	ZH     string `json:"zh"`
	FixZH  string `json:"fixZh"`
	DevZH  string `json:"devZh,omitempty"`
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
	{ai.Down, http.StatusBadGateway,
		"The AI did not manage to answer.", "Try again in a moment.", "`said` holds the AI's own words. Only programs on the same computer get them.",
		"AI 這次沒有答成。", "等一下再試一次。", "`said` 是 AI 自己說的原因，只給同一台電腦上的程式。"},
	{ai.Limit, http.StatusTooManyRequests,
		"This AI's allowance is used up for now.", "Wait until it comes back, or choose another AI for this app on AnyOwl's page.", "",
		"這個 AI 的用量到上限了。", "等它恢復，或到 AnyOwl 的頁面替這個 app 換一個 AI。", ""},
	{ai.NewProgram, http.StatusServiceUnavailable,
		"The AI's program is newer than AnyOwl knows, so it was not run.", "Look for newer adapters on AnyOwl's page, under AI.", "",
		"這個 AI 的程式版本太新，AnyOwl 還不認得，所以沒有執行。", "到 AnyOwl 的頁面，在 AI 那一頁找新的 adapter。", ""},
	{ai.OldProgram, http.StatusServiceUnavailable,
		"The AI's program is too old to be held safely.", "Update it. AnyOwl's page shows how, under AI.", "",
		"這個 AI 的程式版本太舊，沒辦法安全地限制它。", "更新它。AnyOwl 頁面的 AI 那一頁有做法。", ""},
	{BadRequest, http.StatusBadRequest,
		"This app asked in a way AnyOwl does not understand.", "Whoever makes the app has to mend it.", "`said` names the field. A question may have 32 MB in all.",
		"這個 app 的問法 AnyOwl 看不懂。", "要由做這個 app 的人修正。", "`said` 會指出是哪個欄位。一個問題全部最多 32 MB。"},
	{ai.Locked, http.StatusUnprocessableEntity,
		"Something in the text told the AI to use this computer. It was held back, and the answer was thrown away.", "Look at where the text comes from. Asking the same again will not help.", "",
		"文字裡有東西叫 AI 去動這台電腦，已經擋下，這次的回答也丟掉了。", "看看這段文字是哪裡來的。照原樣再問，結果一樣。", ""},
	{Busy, http.StatusTooManyRequests,
		"Too many questions are waiting.", "Try again when some are answered.", "",
		"排隊的問題太多了。", "等前面的答完再試。", ""},
	{ai.Cannot, http.StatusUnprocessableEntity,
		"The AI that answers this app cannot do that.", "Choose another AI for this app on AnyOwl's page.", "Look at `can` in the status before you ask.",
		"回答這個 app 的 AI 做不到這件事。", "到 AnyOwl 的頁面替這個 app 換一個 AI。", "問之前先看狀態裡的 `can`。"},
	{DailyLimit, http.StatusTooManyRequests,
		"This app has used up its questions for today.", "It starts again at midnight. You can raise the number on AnyOwl's page.", "",
		"這個 app 今天的次數用完了。", "半夜歸零。你可以在 AnyOwl 的頁面調高次數。", ""},
	{ai.NoAI, http.StatusServiceUnavailable,
		"There is no AI on your computer that can answer yet.", "Set one up on AnyOwl's page, under AI.", "",
		"你的電腦上還沒有能回答的 AI。", "到 AnyOwl 的頁面，在 AI 那一頁裝好一個。", ""},
	{NotAllowed, http.StatusForbidden,
		"You have not allowed this app to do that.", "You can allow it on AnyOwl's page, at this app.", "To ask for it, connect again with `needs`.",
		"你沒有允許這個 app 做這件事。", "可以到 AnyOwl 的頁面，在這個 app 那裡允許。", "想要這項權限，就帶著 `needs` 再連結一次。"},
	{Unknown, http.StatusNotFound,
		"That is not there any more.", "Start anew.", "A question is kept for 20 minutes after it is answered, a conversation for 60 days, a wish to be linked for 15 minutes.",
		"這個已經不在了。", "請重新開始。", "問題答完後留 20 分鐘，對話留 60 天，等待連結的請求留 15 分鐘。"},
	{NotLinked, http.StatusUnauthorized,
		"This app is not linked with AnyOwl.", "Link it again.", "The token is worth nothing any more: throw it away and connect.",
		"這個 app 沒有連結 AnyOwl。", "請重新連結。", "token 已經沒有用了：丟掉它，再連結一次。"},
	{ai.SignedOut, http.StatusServiceUnavailable,
		"You are not signed in to this AI on your computer.", "Sign in on AnyOwl's page, under AI.", "",
		"你的電腦上還沒登入這個 AI。", "到 AnyOwl 的頁面，在 AI 那一頁登入。", ""},
	{Paused, http.StatusServiceUnavailable,
		"AnyOwl is paused, for this app or for all.", "Press Go on, on AnyOwl's page.", "",
		"AnyOwl 暫停中，可能是這個 app，也可能是全部。", "到 AnyOwl 的頁面按「恢復」。", ""},
	{ShareUsed, http.StatusTooManyRequests,
		"This app may use only a part of your plan, and that part is used up.", "It goes on when the plan starts anew. You can raise the share on AnyOwl's page.", "",
		"你只讓這個 app 用到方案的一部分，現在到了。", "方案重新計算後就能繼續。你可以在 AnyOwl 的頁面調高比例。", ""},
	{ai.Stopped, http.StatusConflict,
		"The question was stopped.", "Ask again if you still want an answer.", "The app or the person stopped it.",
		"這個問題被停掉了。", "還想要答案的話，再問一次。", "是 app 或使用者停的。"},
	{TookLong, http.StatusGatewayTimeout,
		"The answer took longer than allowed.", "Ask for less at once.", "`minutes` gives it more time.",
		"回答超過了時間上限。", "一次問少一點。", "`minutes` 可以給它更多時間。"},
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
