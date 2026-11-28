package poll

import (
	"time"

	"github.com/bwmarrin/discordgo"
)

func EditMessageCommand() *discordgo.ApplicationCommand {
	return &discordgo.ApplicationCommand{}
}

func EditSlashCommand() *discordgo.ApplicationCommand {
	return &discordgo.ApplicationCommand{}
}

func EditFromMessage(session pollSession, interaction *discordgo.Interaction, botUserID string) error {
	return nil
}

func EditFromSlash(session pollSession, interaction *discordgo.Interaction, botUserID string) error {
	return editFromSlash(session, interaction, botUserID, time.Now())
}

func editFromSlash(session pollSession, interaction *discordgo.Interaction, botUserID string, now time.Time) error {
	return nil
}

func IsEditModal(customID string) bool {
	return false
}

func HandleEditModal(session pollSession, interaction *discordgo.Interaction, botUserID string) error {
	return handleEditModal(session, interaction, botUserID, time.Now())
}

func handleEditModal(session pollSession, interaction *discordgo.Interaction, botUserID string, now time.Time) error {
	return nil
}
