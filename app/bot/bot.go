package bot

import (
	"7dayspoll/manage"
	"7dayspoll/poll"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/bwmarrin/discordgo"
)

type Bot struct {
	token string
}

func NewBot(token string) *Bot {
	return &Bot{
		token,
	}
}

const (
	commandKindNative         = "native"
	commandKindClassic        = "classic"
	commandKindEndPollMessage = "end-poll-message"
	commandKindEndPollSlash   = "end-poll-slash"

	commandKindDeletePollMessage = "delete-poll-message"
	commandKindDeletePollSlash   = "delete-poll-slash"

	autocompleteKindEnd    = "end"
	autocompleteKindDelete = "delete"

	componentKindDeletePoll = "delete-poll"
)

// resolveCommandKind is pure: no discordgo dependency.
func resolveCommandKind(name string) (kind string, ok bool) {
	switch name {
	case "poll":
		return commandKindNative, true
	case "poll-classic":
		return commandKindClassic, true
	case "End Poll":
		return commandKindEndPollMessage, true
	case "poll-end":
		return commandKindEndPollSlash, true
	case "Delete Poll":
		return commandKindDeletePollMessage, true
	case "poll-delete":
		return commandKindDeletePollSlash, true
	default:
		return "", false
	}
}

func resolveAutocompleteKind(name string) (kind string, ok bool) {
	switch name {
	case "poll-end":
		return autocompleteKindEnd, true
	case "poll-delete":
		return autocompleteKindDelete, true
	default:
		return "", false
	}
}

func resolveComponentKind(customID string) (kind string, ok bool) {
	if poll.IsDeleteButton(customID) {
		return componentKindDeletePoll, true
	}
	return "", false
}

func handleAutocomplete(s *discordgo.Session, i *discordgo.InteractionCreate) error {
	kind, ok := resolveAutocompleteKind(i.ApplicationCommandData().Name)
	if !ok {
		return nil
	}
	switch kind {
	case autocompleteKindEnd:
		return poll.Autocomplete(s, i.Interaction, s.State.User.ID)
	case autocompleteKindDelete:
		return poll.DeleteAutocomplete(s, i.Interaction, s.State.User.ID)
	}
	return nil
}

func handleComponent(s *discordgo.Session, i *discordgo.InteractionCreate) error {
	kind, ok := resolveComponentKind(i.MessageComponentData().CustomID)
	if !ok {
		return nil
	}
	switch kind {
	case componentKindDeletePoll:
		return poll.HandleDeleteButton(s, i.Interaction, s.State.User.ID)
	}
	return nil
}

func botHandler(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if i.Type == discordgo.InteractionApplicationCommandAutocomplete {
		if err := handleAutocomplete(s, i); err != nil {
			log.Println(err)
		}
		return
	}
	if i.Type == discordgo.InteractionMessageComponent {
		if err := handleComponent(s, i); err != nil {
			log.Println(err)
		}
		return
	}
	if i.Type != discordgo.InteractionApplicationCommand {
		return
	}
	kind, ok := resolveCommandKind(i.ApplicationCommandData().Name)
	if !ok {
		return
	}
	var err error
	switch kind {
	case commandKindNative:
		err = poll.NativePoll(s, i.Interaction)
	case commandKindClassic:
		err = poll.ClassicPoll(s, i.Interaction)
	case commandKindEndPollMessage:
		err = poll.EndFromMessage(s, i.Interaction)
	case commandKindEndPollSlash:
		err = poll.EndFromSlash(s, i.Interaction)
	case commandKindDeletePollMessage:
		err = poll.DeleteFromMessage(s, i.Interaction, s.State.User.ID)
	case commandKindDeletePollSlash:
		err = poll.DeleteFromSlash(s, i.Interaction, s.State.User.ID)
	}
	if err != nil {
		log.Println(err)
	}
}

func messageReactionAddEventHandler(s *discordgo.Session, event *discordgo.MessageReactionAdd) {
	ctx := poll.NewAggregationContext(event.ChannelID, event.MessageID)
	err := poll.AggregatePoll(ctx, s, event.MessageReaction)
	if err != nil {
		log.Println(err)
		return
	}
}
func messageReactionRemoveEventHandler(s *discordgo.Session, event *discordgo.MessageReactionRemove) {
	ctx := poll.NewAggregationContext(event.ChannelID, event.MessageID)
	err := poll.AggregatePoll(ctx, s, event.MessageReaction)
	if err != nil {
		log.Println(err)
		return
	}
}

func (b *Bot) Run() error {
	s, err := discordgo.New(fmt.Sprintf("%s %s", "Bot", b.token))
	if err != nil {
		return err
	}

	s.AddHandler(botHandler)
	s.AddHandler(messageReactionAddEventHandler)
	s.AddHandler(messageReactionRemoveEventHandler)
	err = s.Open()
	if err != nil {
		return err
	}
	defer s.Close()

	manage.Register(s, s.State.User.ID)

	log.Println("=====start=====")
	signalChan := make(chan os.Signal, 1)
	signal.Notify(
		signalChan,
		os.Interrupt,
		syscall.SIGHUP,
		syscall.SIGQUIT,
		syscall.SIGTERM,
	)

	<-signalChan
	return nil
}
