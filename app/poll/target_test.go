package poll

import (
	"testing"

	"github.com/bwmarrin/discordgo"
)

func withSlashOptions(interaction *discordgo.Interaction, options ...*discordgo.ApplicationCommandInteractionDataOption) *discordgo.Interaction {
	interaction.Data = discordgo.ApplicationCommandInteractionData{
		Name:        "poll-edit",
		CommandType: discordgo.ChatApplicationCommand,
		Options:     options,
	}
	return interaction
}

func TestTargetFromSlash_FindsTheMessageOptionByName(t *testing.T) {
	fake := &fakePollSession{channelMessageResult: newDeletablePollMessage()}
	interaction := withSlashOptions(newCreatorInteraction(),
		stringOption("date", "12/20"), stringOption("message", testPollMessageID), stringOption("start-time", "19:00"))

	message, failure := targetFromSlash(fake, interaction, GetI18n(discordgo.EnglishUS))

	if message == nil {
		t.Fatalf("targetFromSlash failed with %q, want the poll message", failure)
	}
	if fake.channelMessageMessageID != testPollMessageID {
		t.Errorf("ChannelMessage messageID = %q, want %q", fake.channelMessageMessageID, testPollMessageID)
	}
}

func TestTargetFromSlash_WithoutMessageOption(t *testing.T) {
	i18n := GetI18n(discordgo.EnglishUS)
	fake := &fakePollSession{channelMessageResult: newDeletablePollMessage()}
	interaction := withSlashOptions(newCreatorInteraction(), stringOption("date", testPollMessageID))

	message, failure := targetFromSlash(fake, interaction, i18n)

	if message != nil {
		t.Fatalf("targetFromSlash resolved %q from an option other than message", message.ID)
	}
	if failure != i18n.PollInvalidMessage {
		t.Errorf("failure = %q, want %q", failure, i18n.PollInvalidMessage)
	}
	if len(fake.calls) != 0 {
		t.Errorf("calls = %v, want none", fake.calls)
	}
}
