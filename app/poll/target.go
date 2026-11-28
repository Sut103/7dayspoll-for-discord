package poll

import "github.com/bwmarrin/discordgo"

func targetFromMessageCommand(interaction *discordgo.Interaction, i18n I18n) (*discordgo.Message, string) {
	data := interaction.ApplicationCommandData()
	if data.Resolved != nil {
		if message := data.Resolved.Messages[data.TargetID]; message != nil {
			return message, ""
		}
	}
	return nil, i18n.PollEndTargetNotFound
}

func targetFromSlash(session pollSession, interaction *discordgo.Interaction, i18n I18n) (*discordgo.Message, string) {
	options := interaction.ApplicationCommandData().Options
	if len(options) == 0 {
		return nil, i18n.PollEndInvalidMessage
	}

	messageID, err := resolveMessageID(options[0].StringValue(), interaction.ChannelID)
	if err != nil {
		return nil, i18n.PollEndInvalidMessage
	}
	// discordgo returns (nil, nil) when the response body is null.
	message, err := session.ChannelMessage(interaction.ChannelID, messageID)
	if err != nil || message == nil {
		return nil, i18n.PollEndTargetNotFound
	}
	return message, ""
}
