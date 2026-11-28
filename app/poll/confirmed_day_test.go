package poll

import (
	"testing"
	"time"

	"github.com/bwmarrin/discordgo"
)

func TestParseVotingEventTitle(t *testing.T) {
	tokyo := mustLoadLocation(t, "Asia/Tokyo")
	tests := []struct {
		name      string
		eventName string
		wantOK    bool
		wantTitle string
		wantI18n  I18n
		wantTZ    *time.Location
	}{
		{"english prefix", "(🗳️Voting)Team dinner", true, "Team dinner", GetI18n(discordgo.EnglishUS), time.Local},
		{"japanese prefix", "(🗳️投票期間中)懇親会", true, "懇親会", GetI18n(discordgo.Japanese), tokyo},
		{"prefix only leaves empty title", "(🗳️投票期間中)", true, "", GetI18n(discordgo.Japanese), tokyo},
		{"no prefix", "Team dinner", false, "", I18n{}, nil},
		{"prefix in the middle", "Team (🗳️Voting)dinner", false, "", I18n{}, nil},
		{"empty name", "", false, "", I18n{}, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok, err := parseVotingEventTitle(tt.eventName)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if ok != tt.wantOK {
				t.Fatalf("ok = %v, want %v", ok, tt.wantOK)
			}
			if !ok {
				return
			}
			if got.Title != tt.wantTitle {
				t.Errorf("Title = %q, want %q", got.Title, tt.wantTitle)
			}
			if got.I18n.VotingPeriod != tt.wantI18n.VotingPeriod {
				t.Errorf("I18n.VotingPeriod = %q, want %q", got.I18n.VotingPeriod, tt.wantI18n.VotingPeriod)
			}
			if got.Location.String() != tt.wantTZ.String() {
				t.Errorf("Location = %v, want %v", got.Location, tt.wantTZ)
			}
		})
	}
}

type answerVotes struct {
	text  string
	votes int
}

func newPollWithVotes(answers []answerVotes) *discordgo.Poll {
	p := &discordgo.Poll{Results: &discordgo.PollResults{}}
	for i, a := range answers {
		id := i + 1
		p.Answers = append(p.Answers, discordgo.PollAnswer{
			AnswerID: id,
			Media:    &discordgo.PollMedia{Text: a.text},
		})
		if a.votes > 0 {
			p.Results.AnswerCounts = append(p.Results.AnswerCounts, &discordgo.PollAnswerCount{ID: id, Count: a.votes})
		}
	}
	return p
}

func TestResolveConfirmedDay(t *testing.T) {
	tokyo := mustLoadLocation(t, "Asia/Tokyo")
	en := GetI18n(discordgo.EnglishUS)
	ja := GetI18n(discordgo.Japanese)
	septFirst := time.Date(2025, 9, 1, 0, 0, 0, 0, tokyo)
	day := func(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, tokyo) }

	candidates := func(a, b, c int) []answerVotes {
		return []answerVotes{
			{"08/28 (Thu)", a}, {"08/29 (Fri)", b}, {"08/30 (Sat)", c}, {"Absence", 0},
		}
	}

	tests := []struct {
		name       string
		poll       *discordgo.Poll
		i18n       I18n
		eventStart time.Time
		now        time.Time
		want       time.Time
		wantOK     bool
	}{
		{"single most voted day", newPollWithVotes(candidates(1, 3, 2)), en, septFirst, time.Date(2025, 8, 25, 12, 0, 0, 0, tokyo), day(2025, 8, 29), true},
		{"tie picks earliest day", newPollWithVotes(candidates(0, 2, 2)), en, septFirst, time.Date(2025, 8, 25, 12, 0, 0, 0, tokyo), day(2025, 8, 29), true},
		{"tie skips elapsed day", newPollWithVotes(candidates(2, 1, 2)), en, septFirst, time.Date(2025, 8, 28, 23, 59, 59, 1, tokyo), day(2025, 8, 30), true},
		{"today before 23:59:59 is not elapsed", newPollWithVotes(candidates(3, 1, 0)), en, septFirst, time.Date(2025, 8, 28, 23, 59, 58, 0, tokyo), day(2025, 8, 28), true},
		{"today at 23:59:59 is not elapsed", newPollWithVotes(candidates(3, 1, 0)), en, septFirst, time.Date(2025, 8, 28, 23, 59, 59, 0, tokyo), day(2025, 8, 28), true},
		{"single most voted day elapsed", newPollWithVotes(candidates(3, 1, 0)), en, septFirst, day(2025, 8, 29), time.Time{}, false},
		{"all tied days elapsed", newPollWithVotes(candidates(2, 2, 1)), en, septFirst, day(2025, 8, 30), time.Time{}, false},
		{"no votes", newPollWithVotes(candidates(0, 0, 0)), en, septFirst, day(2025, 8, 25), time.Time{}, false},
		{"results nil", &discordgo.Poll{Answers: newPollWithVotes(candidates(0, 0, 0)).Answers}, en, septFirst, day(2025, 8, 25), time.Time{}, false},
		{"nil poll", nil, en, septFirst, day(2025, 8, 25), time.Time{}, false},
		{"nil answer count entry is ignored", func() *discordgo.Poll {
			p := newPollWithVotes(candidates(0, 1, 0))
			p.Results.AnswerCounts = append([]*discordgo.PollAnswerCount{nil}, p.Results.AnswerCounts...)
			return p
		}(), en, septFirst, day(2025, 8, 25), day(2025, 8, 29), true},
		{"answer count for unknown id is ignored", func() *discordgo.Poll {
			p := newPollWithVotes(candidates(0, 1, 0))
			p.Results.AnswerCounts = append(p.Results.AnswerCounts, &discordgo.PollAnswerCount{ID: 99, Count: 10})
			return p
		}(), en, septFirst, day(2025, 8, 25), day(2025, 8, 29), true},
		{"absence with most votes is excluded", newPollWithVotes([]answerVotes{
			{"08/28 (Thu)", 1}, {"08/29 (Fri)", 0}, {"Absence", 5},
		}), en, septFirst, day(2025, 8, 25), day(2025, 8, 28), true},
		{"only absence voted", newPollWithVotes([]answerVotes{
			{"08/28 (Thu)", 0}, {"Absence", 5},
		}), en, septFirst, day(2025, 8, 25), time.Time{}, false},
		{"unparsable choice is excluded", newPollWithVotes([]answerVotes{
			{"Anything goes", 9}, {"08/29 (Fri)", 1},
		}), en, septFirst, day(2025, 8, 25), day(2025, 8, 29), true},
		{"japanese choices and absence", newPollWithVotes([]answerVotes{
			{"08/29 (金)", 2}, {"08/30 (土)", 1}, {"欠席", 4},
		}), ja, septFirst, day(2025, 8, 25), day(2025, 8, 29), true},
		{"choice month after event month belongs to previous year", newPollWithVotes([]answerVotes{
			{"12/30 (Tue)", 1}, {"12/31 (Wed)", 3}, {"01/01 (Thu)", 2}, {"01/02 (Fri)", 0},
		}), en, time.Date(2026, 1, 2, 0, 0, 0, 0, tokyo), time.Date(2025, 12, 28, 9, 0, 0, 0, tokyo), day(2025, 12, 31), true},
		{"choice in event month stays in event year", newPollWithVotes([]answerVotes{
			{"12/30 (Tue)", 1}, {"01/01 (Thu)", 3}, {"01/02 (Fri)", 0},
		}), en, time.Date(2026, 1, 2, 0, 0, 0, 0, tokyo), time.Date(2025, 12, 28, 9, 0, 0, 0, tokyo), day(2026, 1, 1), true},
		{"event start is interpreted in the given timezone", newPollWithVotes([]answerVotes{
			{"12/31 (Wed)", 0}, {"01/01 (Thu)", 1},
		}), en, time.Date(2025, 12, 31, 16, 0, 0, 0, time.UTC), day(2025, 12, 28), day(2026, 1, 1), true},
		{"date that does not exist in the year is excluded", newPollWithVotes([]answerVotes{
			{"02/28 (Sat)", 1}, {"02/29 (Sun)", 5}, {"03/01 (Sun)", 0},
		}), en, time.Date(2026, 3, 1, 0, 0, 0, 0, tokyo), day(2026, 2, 20), day(2026, 2, 28), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := resolveConfirmedDay(tt.poll, tt.i18n, tt.eventStart, tokyo, tt.now)
			if ok != tt.wantOK {
				t.Fatalf("ok = %v, want %v", ok, tt.wantOK)
			}
			if !got.Equal(tt.want) {
				t.Errorf("day = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestResolveCorrectedEventTimes(t *testing.T) {
	tokyo := mustLoadLocation(t, "Asia/Tokyo")
	confirmed := time.Date(2025, 8, 29, 0, 0, 0, 0, tokyo)
	wantEnd := time.Date(2025, 8, 29, 23, 59, 59, 0, tokyo)

	tests := []struct {
		name      string
		now       time.Time
		wantStart time.Time
	}{
		{"future day starts at midnight", time.Date(2025, 8, 25, 12, 0, 0, 0, tokyo), confirmed},
		{"start equal to now is kept", confirmed, confirmed},
		{"past midnight bumps start to now plus one minute", time.Date(2025, 8, 29, 10, 30, 0, 0, tokyo), time.Date(2025, 8, 29, 10, 31, 0, 0, tokyo)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start, end := resolveCorrectedEventTimes(confirmed, tt.now)
			if !start.Equal(tt.wantStart) {
				t.Errorf("start = %v, want %v", start, tt.wantStart)
			}
			if !end.Equal(wantEnd) {
				t.Errorf("end = %v, want %v", end, wantEnd)
			}
		})
	}
}
