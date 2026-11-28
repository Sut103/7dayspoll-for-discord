package poll

import (
	"fmt"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
)

type votingEventTitle struct {
	Title    string
	I18n     I18n
	Location *time.Location
}

func parseVotingEventTitle(eventName string) (votingEventTitle, bool, error) {
	for locale, i18n := range i18nByLocale {
		title, found := strings.CutPrefix(eventName, i18n.VotingPeriod)
		if !found {
			continue
		}
		location, err := GetTimeZone(locale)
		if err != nil {
			return votingEventTitle{}, false, err
		}
		return votingEventTitle{Title: title, I18n: i18n, Location: location}, true, nil
	}
	return votingEventTitle{}, false, nil
}

func resolveConfirmedDay(p *discordgo.Poll, i18n I18n, eventStart time.Time, location *time.Location, now time.Time) (time.Time, bool) {
	if p == nil || p.Results == nil {
		return time.Time{}, false
	}

	votes := map[int]int{}
	for _, count := range p.Results.AnswerCounts {
		if count != nil {
			votes[count.ID] = count.Count
		}
	}

	startInLocation := eventStart.In(location)
	var days []time.Time
	var counts []int
	maxVotes := 0
	for _, answer := range p.Answers {
		if answer.Media == nil || answer.Media.Text == i18n.Absence {
			continue
		}
		day, ok := parseChoiceDay(answer.Media.Text, startInLocation, location)
		if !ok {
			continue
		}
		n := votes[answer.AnswerID]
		days = append(days, day)
		counts = append(counts, n)
		if n > maxVotes {
			maxVotes = n
		}
	}
	if maxVotes == 0 {
		return time.Time{}, false
	}

	var confirmed time.Time
	found := false
	for i, day := range days {
		if counts[i] != maxVotes || endOfDay(day).Before(now) {
			continue
		}
		if !found || day.Before(confirmed) {
			confirmed = day
			found = true
		}
	}
	return confirmed, found
}

func parseChoiceDay(choice string, eventStart time.Time, location *time.Location) (time.Time, bool) {
	var month, day int
	if _, err := fmt.Sscanf(choice, "%d/%d", &month, &day); err != nil {
		return time.Time{}, false
	}
	year := eventStart.Year()
	if time.Month(month) > eventStart.Month() {
		year--
	}
	parsed := time.Date(year, time.Month(month), day, 0, 0, 0, 0, location)
	if int(parsed.Month()) != month || parsed.Day() != day {
		return time.Time{}, false
	}
	return parsed, true
}

func endOfDay(day time.Time) time.Time {
	return time.Date(day.Year(), day.Month(), day.Day(), 23, 59, 59, 0, day.Location())
}

func resolveCorrectedEventTimes(confirmedDay, now time.Time) (time.Time, time.Time) {
	start := confirmedDay
	if start.Before(now) {
		start = now.Add(1 * time.Minute)
	}
	return start, endOfDay(confirmedDay)
}
