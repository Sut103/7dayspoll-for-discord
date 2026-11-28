package manage

import "github.com/bwmarrin/discordgo"

type bulkOverwriteCall struct {
	appID    string
	guildID  string
	commands []*discordgo.ApplicationCommand
}

type deleteCall struct {
	appID   string
	guildID string
	cmdID   string
}

// fakeCommandSession is a hand-written test double for commandSession.
type fakeCommandSession struct {
	bulkOverwriteCalls []bulkOverwriteCall
	bulkOverwriteErr   error

	applicationCommandsResult []*discordgo.ApplicationCommand
	applicationCommandsErr    error

	deleteCalls []deleteCall
	// deleteErrs[i] is returned by the i-th ApplicationCommandDelete call; missing/nil means no error.
	deleteErrs []error
}

func (f *fakeCommandSession) ApplicationCommandBulkOverwrite(appID string, guildID string, commands []*discordgo.ApplicationCommand, options ...discordgo.RequestOption) ([]*discordgo.ApplicationCommand, error) {
	f.bulkOverwriteCalls = append(f.bulkOverwriteCalls, bulkOverwriteCall{appID: appID, guildID: guildID, commands: commands})
	if f.bulkOverwriteErr != nil {
		return nil, f.bulkOverwriteErr
	}
	return commands, nil
}

func (f *fakeCommandSession) ApplicationCommands(appID string, guildID string, options ...discordgo.RequestOption) ([]*discordgo.ApplicationCommand, error) {
	if f.applicationCommandsErr != nil {
		return nil, f.applicationCommandsErr
	}
	return f.applicationCommandsResult, nil
}

func (f *fakeCommandSession) ApplicationCommandDelete(appID string, guildID string, cmdID string, options ...discordgo.RequestOption) error {
	callIndex := len(f.deleteCalls)
	f.deleteCalls = append(f.deleteCalls, deleteCall{appID: appID, guildID: guildID, cmdID: cmdID})
	if callIndex < len(f.deleteErrs) && f.deleteErrs[callIndex] != nil {
		return f.deleteErrs[callIndex]
	}
	return nil
}
