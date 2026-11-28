package poll

import (
	"time"

	"github.com/bwmarrin/discordgo"
)

type I18n struct {
	Weekdays               []string
	Absence                string
	DefaultTitle           string
	VotingPeriod           string
	PollMessage            string
	PollNotFound           string
	PollAlreadyEnded       string
	PollEndNoPermission    string
	PollEndFailed          string
	PollEndSuccess         string
	PollEndInvalidMessage  string
	PollEndTargetNotFound  string
	PollDeleteNoPermission string
	PollDeleteConfirm      string
	PollDeleteConfirmLabel string
	PollDeleteCancelLabel  string
	PollDeleteCanceled     string
	PollDeleteSuccess      string
	PollDeleteFailed       string
	PollDeleteEventFailed  string
	PollDeleteLinkFailed   string
}

func GetI18n(lang discordgo.Locale) I18n {
	return I18n{
		Weekdays:               getWeekdays(lang),
		Absence:                getAbsence(lang),
		DefaultTitle:           getTitle(lang),
		VotingPeriod:           getVotingPeriod(lang),
		PollMessage:            getPollMessage(lang),
		PollNotFound:           getPollNotFound(lang),
		PollAlreadyEnded:       getPollAlreadyEnded(lang),
		PollEndNoPermission:    getPollEndNoPermission(lang),
		PollEndFailed:          getPollEndFailed(lang),
		PollEndSuccess:         getPollEndSuccess(lang),
		PollEndInvalidMessage:  getPollEndInvalidMessage(lang),
		PollEndTargetNotFound:  getPollEndTargetNotFound(lang),
		PollDeleteNoPermission: getPollDeleteNoPermission(lang),
		PollDeleteConfirm:      getPollDeleteConfirm(lang),
		PollDeleteConfirmLabel: getPollDeleteConfirmLabel(lang),
		PollDeleteCancelLabel:  getPollDeleteCancelLabel(lang),
		PollDeleteCanceled:     getPollDeleteCanceled(lang),
		PollDeleteSuccess:      getPollDeleteSuccess(lang),
		PollDeleteFailed:       getPollDeleteFailed(lang),
		PollDeleteEventFailed:  getPollDeleteEventFailed(lang),
		PollDeleteLinkFailed:   getPollDeleteLinkFailed(lang),
	}
}

func GetTimeZone(lang discordgo.Locale) (*time.Location, error) {
	timezone := map[discordgo.Locale]string{
		discordgo.Japanese: "Asia/Tokyo",
	}
	tz, ok := timezone[lang]
	if !ok {
		return time.Local, nil
	}
	// Can fail without host tzdata (e.g. a minimal self-hosted container);
	// too environment-dependent to reproduce in tests.
	return time.LoadLocation(tz)
}

func getWeekdays(lang discordgo.Locale) []string {
	localeWeekdays := map[discordgo.Locale][]string{
		discordgo.EnglishUS: {"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"},
		discordgo.Japanese:  {"日", "月", "火", "水", "木", "金", "土"},
	}
	weekdays, ok := localeWeekdays[lang]
	if !ok {
		return localeWeekdays[discordgo.EnglishUS]
	}
	return weekdays
}

func getAbsence(lang discordgo.Locale) string {
	absence := map[discordgo.Locale]string{
		discordgo.EnglishUS: "Absence",
		discordgo.Japanese:  "欠席",
	}
	name, ok := absence[lang]
	if !ok {
		return absence[discordgo.EnglishUS]
	}
	return name
}

func getTitle(lang discordgo.Locale) string {
	title := map[discordgo.Locale]string{
		discordgo.EnglishUS: "Poll",
		discordgo.Japanese:  "投票",
	}
	name, ok := title[lang]
	if !ok {
		return title[discordgo.EnglishUS]
	}
	return name
}

func getVotingPeriod(lang discordgo.Locale) string {
	votingPeriod := map[discordgo.Locale]string{
		discordgo.EnglishUS: "(🗳️Voting)",
		discordgo.Japanese:  "(🗳️投票期間中)",
	}
	name, ok := votingPeriod[lang]
	if !ok {
		return votingPeriod[discordgo.EnglishUS]
	}
	return name
}

func getPollMessage(lang discordgo.Locale) string {
	pollMessage := map[discordgo.Locale]string{
		discordgo.EnglishUS: "Poll message",
		discordgo.Japanese:  "投票メッセージ",
	}
	name, ok := pollMessage[lang]
	if !ok {
		return pollMessage[discordgo.EnglishUS]
	}
	return name
}

func getPollNotFound(lang discordgo.Locale) string {
	pollNotFound := map[discordgo.Locale]string{
		discordgo.EnglishUS: "This message doesn't have a poll.",
		discordgo.Japanese:  "このメッセージには投票がありません。",
	}
	name, ok := pollNotFound[lang]
	if !ok {
		return pollNotFound[discordgo.EnglishUS]
	}
	return name
}

func getPollAlreadyEnded(lang discordgo.Locale) string {
	pollAlreadyEnded := map[discordgo.Locale]string{
		discordgo.EnglishUS: "This poll has already ended.",
		discordgo.Japanese:  "この投票はすでに終了しています。",
	}
	name, ok := pollAlreadyEnded[lang]
	if !ok {
		return pollAlreadyEnded[discordgo.EnglishUS]
	}
	return name
}

func getPollEndNoPermission(lang discordgo.Locale) string {
	pollEndNoPermission := map[discordgo.Locale]string{
		discordgo.EnglishUS: "Only the poll's creator or a member with Manage Messages can end it.",
		discordgo.Japanese:  "投票を終了できるのは投稿者か「メッセージの管理」権限を持つメンバーのみです。",
	}
	name, ok := pollEndNoPermission[lang]
	if !ok {
		return pollEndNoPermission[discordgo.EnglishUS]
	}
	return name
}

func getPollEndFailed(lang discordgo.Locale) string {
	pollEndFailed := map[discordgo.Locale]string{
		discordgo.EnglishUS: "Failed to end the poll. Please try again.",
		discordgo.Japanese:  "投票の終了に失敗しました。もう一度お試しください。",
	}
	name, ok := pollEndFailed[lang]
	if !ok {
		return pollEndFailed[discordgo.EnglishUS]
	}
	return name
}

func getPollEndSuccess(lang discordgo.Locale) string {
	pollEndSuccess := map[discordgo.Locale]string{
		discordgo.EnglishUS: "The poll has been ended.",
		discordgo.Japanese:  "投票を終了しました。",
	}
	name, ok := pollEndSuccess[lang]
	if !ok {
		return pollEndSuccess[discordgo.EnglishUS]
	}
	return name
}

func getPollEndInvalidMessage(lang discordgo.Locale) string {
	pollEndInvalidMessage := map[discordgo.Locale]string{
		discordgo.EnglishUS: "That doesn't look like a message in this channel. Use a message link or ID from this channel.",
		discordgo.Japanese:  "このチャンネル内のメッセージとして認識できませんでした。このチャンネルのメッセージリンクかIDを指定してください。",
	}
	name, ok := pollEndInvalidMessage[lang]
	if !ok {
		return pollEndInvalidMessage[discordgo.EnglishUS]
	}
	return name
}

func getPollEndTargetNotFound(lang discordgo.Locale) string {
	pollEndTargetNotFound := map[discordgo.Locale]string{
		discordgo.EnglishUS: "That poll message could not be found in this channel.",
		discordgo.Japanese:  "このチャンネルでその投票メッセージを見つけられませんでした。",
	}
	name, ok := pollEndTargetNotFound[lang]
	if !ok {
		return pollEndTargetNotFound[discordgo.EnglishUS]
	}
	return name
}

func getPollDeleteNoPermission(lang discordgo.Locale) string {
	pollDeleteNoPermission := map[discordgo.Locale]string{
		discordgo.EnglishUS: "Only the poll's creator can delete it.",
		discordgo.Japanese:  "投票を削除できるのは投稿者のみです。",
	}
	name, ok := pollDeleteNoPermission[lang]
	if !ok {
		return pollDeleteNoPermission[discordgo.EnglishUS]
	}
	return name
}

func getPollDeleteConfirm(lang discordgo.Locale) string {
	pollDeleteConfirm := map[discordgo.Locale]string{
		discordgo.EnglishUS: "Delete the poll \"%s\"? Its linked event and event link message will also be deleted.",
		discordgo.Japanese:  "投票「%s」を削除しますか？紐付くイベントとイベントリンクのメッセージも削除されます。",
	}
	name, ok := pollDeleteConfirm[lang]
	if !ok {
		return pollDeleteConfirm[discordgo.EnglishUS]
	}
	return name
}

func getPollDeleteConfirmLabel(lang discordgo.Locale) string {
	pollDeleteConfirmLabel := map[discordgo.Locale]string{
		discordgo.EnglishUS: "Delete",
		discordgo.Japanese:  "削除する",
	}
	name, ok := pollDeleteConfirmLabel[lang]
	if !ok {
		return pollDeleteConfirmLabel[discordgo.EnglishUS]
	}
	return name
}

func getPollDeleteCancelLabel(lang discordgo.Locale) string {
	pollDeleteCancelLabel := map[discordgo.Locale]string{
		discordgo.EnglishUS: "Cancel",
		discordgo.Japanese:  "キャンセル",
	}
	name, ok := pollDeleteCancelLabel[lang]
	if !ok {
		return pollDeleteCancelLabel[discordgo.EnglishUS]
	}
	return name
}

func getPollDeleteCanceled(lang discordgo.Locale) string {
	pollDeleteCanceled := map[discordgo.Locale]string{
		discordgo.EnglishUS: "Deletion canceled.",
		discordgo.Japanese:  "削除をキャンセルしました。",
	}
	name, ok := pollDeleteCanceled[lang]
	if !ok {
		return pollDeleteCanceled[discordgo.EnglishUS]
	}
	return name
}

func getPollDeleteSuccess(lang discordgo.Locale) string {
	pollDeleteSuccess := map[discordgo.Locale]string{
		discordgo.EnglishUS: "The poll has been deleted.",
		discordgo.Japanese:  "投票を削除しました。",
	}
	name, ok := pollDeleteSuccess[lang]
	if !ok {
		return pollDeleteSuccess[discordgo.EnglishUS]
	}
	return name
}

func getPollDeleteFailed(lang discordgo.Locale) string {
	pollDeleteFailed := map[discordgo.Locale]string{
		discordgo.EnglishUS: "Failed to delete the poll. Please try again.",
		discordgo.Japanese:  "投票の削除に失敗しました。もう一度お試しください。",
	}
	name, ok := pollDeleteFailed[lang]
	if !ok {
		return pollDeleteFailed[discordgo.EnglishUS]
	}
	return name
}

func getPollDeleteEventFailed(lang discordgo.Locale) string {
	pollDeleteEventFailed := map[discordgo.Locale]string{
		discordgo.EnglishUS: "The linked event could not be deleted. Please delete it manually.",
		discordgo.Japanese:  "紐付くイベントを削除できませんでした。手動で削除してください。",
	}
	name, ok := pollDeleteEventFailed[lang]
	if !ok {
		return pollDeleteEventFailed[discordgo.EnglishUS]
	}
	return name
}

func getPollDeleteLinkFailed(lang discordgo.Locale) string {
	pollDeleteLinkFailed := map[discordgo.Locale]string{
		discordgo.EnglishUS: "The event link message could not be deleted. Please delete it manually.",
		discordgo.Japanese:  "イベントリンクのメッセージを削除できませんでした。手動で削除してください。",
	}
	name, ok := pollDeleteLinkFailed[lang]
	if !ok {
		return pollDeleteLinkFailed[discordgo.EnglishUS]
	}
	return name
}

func FloatPtr(v float64) *float64 {
	return &v
}

func truncateRunes(s string, maxLen int) string {
	r := []rune(s)
	if len(r) <= maxLen {
		return s
	}
	return string(r[:maxLen])
}
