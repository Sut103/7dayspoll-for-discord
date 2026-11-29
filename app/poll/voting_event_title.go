package poll

import (
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
)

type votingEventTitle struct {
	Title    string
	I18n     I18n
	Location *time.Location
}

func matchVotingPrefix(eventName string) (discordgo.Locale, string, bool) {
	for locale, i18n := range i18nByLocale {
		if title, found := strings.CutPrefix(eventName, i18n.VotingPeriod); found {
			return locale, title, true
		}
	}
	return "", "", false
}

func hasVotingPrefix(eventName string) bool {
	_, _, ok := matchVotingPrefix(eventName)
	return ok
}

func parseVotingEventTitle(eventName string) (votingEventTitle, bool, error) {
	locale, title, ok := matchVotingPrefix(eventName)
	if !ok {
		return votingEventTitle{}, false, nil
	}
	location, err := GetTimeZone(locale)
	if err != nil {
		return votingEventTitle{}, false, err
	}
	return votingEventTitle{Title: title, I18n: i18nByLocale[locale], Location: location}, true, nil
}
