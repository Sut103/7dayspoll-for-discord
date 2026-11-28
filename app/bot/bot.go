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
	commandKindEndPollMessage = "end-poll-message"
	commandKindEndPollSlash   = "end-poll-slash"
)

// resolveCommandKind is pure: no discordgo dependency.
func resolveCommandKind(name string) (kind string, ok bool) {
	switch name {
	case "poll":
		return commandKindNative, true
	case "End Poll":
		return commandKindEndPollMessage, true
	case "poll-end":
		return commandKindEndPollSlash, true
	default:
		return "", false
	}
}

func supportsAutocomplete(name string) bool {
	return name == "poll-end"
}

func botHandler(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if i.Type == discordgo.InteractionApplicationCommandAutocomplete {
		if supportsAutocomplete(i.ApplicationCommandData().Name) {
			if err := poll.Autocomplete(s, i.Interaction, s.State.User.ID); err != nil {
				log.Println(err)
			}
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
	case commandKindEndPollMessage:
		err = poll.EndFromMessage(s, i.Interaction)
	case commandKindEndPollSlash:
		err = poll.EndFromSlash(s, i.Interaction)
	}
	if err != nil {
		log.Println(err)
	}
}

func (b *Bot) Run() error {
	s, err := discordgo.New(fmt.Sprintf("%s %s", "Bot", b.token))
	if err != nil {
		return err
	}

	s.AddHandler(botHandler)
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
