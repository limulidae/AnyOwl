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
	Code    string `json:"code"`
	Status  int    `json:"status"`
	Message string `json:"message"`
	Fix     string `json:"fix"`
	Dev     string `json:"dev,omitempty"`
}

// The codes that are the desk's own.
const (
	BadRequest = "bad_request"
	Busy       = "busy"
	DailyLimit = "daily_limit"
	NotAllowed = "not_allowed"
	NotLinked  = "not_linked"
	OddAnswer  = "wrong_format"
	Paused     = "paused"
	ShareDark  = "share_unknown"
	ShareUsed  = "share_used_up"
	TookLong   = "took_too_long"
	TooLong    = "too_long"
	Unknown    = ai.Forgot
)

// Errors are all of them.
var Errors = []Meaning{
	{ai.Down, http.StatusBadGateway,
		"The AI could not answer.", "Try again in a moment.", "`said` holds the AI's own words. Only programs on the same computer get them."},
	{ai.Limit, http.StatusTooManyRequests,
		"You have reached this AI's usage limit for now.", "Wait until the limit resets, or choose another AI for this app on the AnyOwl page.", ""},
	{ai.NewProgram, http.StatusServiceUnavailable,
		"The AI's program is newer than the versions AnyOwl knows, so AnyOwl did not run it.", "Look for new adapters on the AnyOwl page, under AI.", ""},
	{ai.OldProgram, http.StatusServiceUnavailable,
		"The AI's program is too old for AnyOwl to limit it safely.", "Update the program. The AnyOwl page shows how, under AI.", ""},
	{BadRequest, http.StatusBadRequest,
		"AnyOwl does not understand what this app sent.", "The developer of the app has to fix this.", "`said` names the field."},
	{ai.Locked, http.StatusUnprocessableEntity,
		"Something in the text told the AI to use this computer. AnyOwl blocked it and deleted the answer.", "Check where the text came from. If you ask the same again, the result will be the same.", ""},
	{Busy, http.StatusTooManyRequests,
		"Too many questions are waiting.", "Try again when some of them are answered.", ""},
	{ai.Cannot, http.StatusUnprocessableEntity,
		"The AI for this app cannot do that.", "Choose another AI for this app on the AnyOwl page.", "Look at `can` in the status before you ask."},
	{DailyLimit, http.StatusTooManyRequests,
		"This app has reached its limit for today.", "The limit resets at midnight. You can raise it on the AnyOwl page.", ""},
	{ai.NoAI, http.StatusServiceUnavailable,
		"No AI on your computer is ready.", "On the AnyOwl page, under AI, turn one on or set one up.", ""},
	{NotAllowed, http.StatusForbidden,
		"You have not allowed this app to do that.", "You can allow it on the AnyOwl page, under this app.", "To ask for it, connect again with `needs`."},
	{Unknown, http.StatusNotFound,
		"This does not exist any more.", "Please start again.", "A question is kept for 20 minutes after the answer, a conversation for 60 days, a request to link for 15 minutes. The AI's own program may delete a conversation earlier."},
	{NotLinked, http.StatusUnauthorized,
		"This app is not connected to AnyOwl.", "Connect it again.", "The token does not work any more. Delete it and connect again."},
	{ai.SignedOut, http.StatusServiceUnavailable,
		"You are not signed in to this AI on your computer.", "Sign in on the AnyOwl page, under AI.", ""},
	{Paused, http.StatusServiceUnavailable,
		"AnyOwl is paused, for this app or for all apps.", "Press Resume on the AnyOwl page.", ""},
	{ShareDark, http.StatusServiceUnavailable,
		"AnyOwl cannot see how much of your plan is used, so it did not ask your AI.", "Try again in a few minutes, or remove this limit on the AnyOwl page.", "The person limited this app to a part of their plan."},
	{ShareUsed, http.StatusTooManyRequests,
		"This app has reached the part of your plan that you allowed.", "It can go on when the plan resets. You can raise the limit on the AnyOwl page.", ""},
	{ai.Stopped, http.StatusConflict,
		"The question was stopped.", "Ask again if you still want an answer.", "The app or the person stopped it."},
	{TooLong, http.StatusRequestEntityTooLarge,
		"The question is too long.", "Ask about less text at once.", "`text` can have 8 MB, `system` 400 KB, and one question 32 MB in all."},
	{TookLong, http.StatusGatewayTimeout,
		"The answer took too long.", "Ask for less at once.", "Set `minutes` to allow more time."},
	{OddAnswer, http.StatusBadGateway,
		"The answer of the AI does not have the format that this app needs.", "Try again, or choose another AI for this app on the AnyOwl page.", "Only questions with a `schema` get this error. `said` tells programs on the same computer what is wrong."},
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
func Say(code, said string) Event {
	m := Mean(code)
	return Event{Type: "error", Code: m.Code, Message: m.Message, Fix: m.Fix, Said: said}
}

// of puts the name of the AI into the words, where it is known.
func (e Event) of(name string) Event {
	if name != "" {
		e.Message = strings.Replace(e.Message, "this AI", name, 1)
	}
	return e
}
