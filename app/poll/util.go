package poll

import (
	"time"

	"github.com/bwmarrin/discordgo"
)

type I18n struct {
	Weekdays                  []string
	Absence                   string
	DefaultTitle              string
	VotingPeriod              string
	PollMessage               string
	PollNotFound              string
	PollAlreadyEnded          string
	PollEndNoPermission       string
	PollEndFailed             string
	PollEndSuccess            string
	PollInvalidMessage        string
	PollTargetNotFound        string
	PollDeleteNoPermission    string
	PollDeleteConfirm         string
	PollDeleteConfirmLabel    string
	PollDeleteCancelLabel     string
	PollDeleteCanceled        string
	PollDeleteSuccess         string
	PollDeleteFailed          string
	PollDeleteEventFailed     string
	PollDeleteLinkFailed      string
	PollEditNoPermission      string
	PollEditEventNotFound     string
	PollEditEventNotScheduled string
	PollEditInvalidFormat     string
	PollEditInvalidRange      string
	PollEditStartInPast       string
	PollEditFailed            string
	PollEditSuccess           string
	PollEditModalTitle        string
	PollEditDateLabel         string
	PollEditStartTimeLabel    string
	PollEditEndTimeLabel      string
}

var i18nByLocale = map[discordgo.Locale]I18n{
	discordgo.EnglishUS: {
		Weekdays:               []string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"},
		Absence:                "Absence",
		DefaultTitle:           "Poll",
		VotingPeriod:           "(🗳️Voting)",
		PollMessage:            "Poll message",
		PollNotFound:           "This message doesn't have a poll.",
		PollAlreadyEnded:       "This poll has already ended.",
		PollEndNoPermission:    "Only the poll's creator or a member with Manage Messages can end it.",
		PollEndFailed:          "Failed to end the poll. Please try again.",
		PollEndSuccess:         "The poll has been ended.",
		PollInvalidMessage:     "That doesn't look like a message in this channel. Use a message link or ID from this channel.",
		PollTargetNotFound:     "That poll message could not be found in this channel.",
		PollDeleteNoPermission: "Only the poll's creator can delete it.",
		PollDeleteConfirm:      "Delete the poll \"%s\"? Its linked event and event link message will also be deleted.",
		PollDeleteConfirmLabel: "Delete",
		PollDeleteCancelLabel:  "Cancel",
		PollDeleteCanceled:     "Deletion canceled.",
		PollDeleteSuccess:      "The poll has been deleted.",
		PollDeleteFailed:       "Failed to delete the poll. Please try again.",
		PollDeleteEventFailed:  "The linked event could not be deleted. Please delete it manually.",
		PollDeleteLinkFailed:   "The event link message could not be deleted. Please delete it manually.",
	},
	discordgo.Japanese: {
		Weekdays:               []string{"日", "月", "火", "水", "木", "金", "土"},
		Absence:                "欠席",
		DefaultTitle:           "投票",
		VotingPeriod:           "(🗳️投票期間中)",
		PollMessage:            "投票メッセージ",
		PollNotFound:           "このメッセージには投票がありません。",
		PollAlreadyEnded:       "この投票はすでに終了しています。",
		PollEndNoPermission:    "投票を終了できるのは投稿者か「メッセージの管理」権限を持つメンバーのみです。",
		PollEndFailed:          "投票の終了に失敗しました。もう一度お試しください。",
		PollEndSuccess:         "投票を終了しました。",
		PollInvalidMessage:     "このチャンネル内のメッセージとして認識できませんでした。このチャンネルのメッセージリンクかIDを指定してください。",
		PollTargetNotFound:     "このチャンネルでその投票メッセージを見つけられませんでした。",
		PollDeleteNoPermission: "投票を削除できるのは投稿者のみです。",
		PollDeleteConfirm:      "投票「%s」を削除しますか？紐付くイベントとイベントリンクのメッセージも削除されます。",
		PollDeleteConfirmLabel: "削除する",
		PollDeleteCancelLabel:  "キャンセル",
		PollDeleteCanceled:     "削除をキャンセルしました。",
		PollDeleteSuccess:      "投票を削除しました。",
		PollDeleteFailed:       "投票の削除に失敗しました。もう一度お試しください。",
		PollDeleteEventFailed:  "紐付くイベントを削除できませんでした。手動で削除してください。",
		PollDeleteLinkFailed:   "イベントリンクのメッセージを削除できませんでした。手動で削除してください。",
	},
}

func GetI18n(lang discordgo.Locale) I18n {
	if i18n, ok := i18nByLocale[lang]; ok {
		return i18n
	}
	return i18nByLocale[discordgo.EnglishUS]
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
