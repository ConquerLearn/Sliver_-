package settings

import (
	"github.com/AlecAivazis/survey/v2"
	"github.com/bishopfox/sliver/client/assets"
	"github.com/bishopfox/sliver/client/console"
	"github.com/spf13/cobra"
)

// SettingsAutoAdultCmd - The client settings command.
func SettingsAutoAdultCmd(cmd *cobra.Command, con *console.SliverClient, args []string) {
	var err error
	if con.Settings == nil {
		con.Settings, err = assets.LoadSettings()
		if err != nil {
			con.PrintErrorf("%s\n", err)
			return
		}
	}
	con.Settings.AutoAdult = !con.Settings.AutoAdult
	con.PrintInfof("Auto Adult = %v\n", con.Settings.AutoAdult)
}

// IsUserAnAdult - This should be called for any dangerous (OPSEC-wise) functions.
func IsUserAnAdult(con *console.SliverClient) bool {
	if GetAutoAdult(con) {
		return true
	}
	confirm := false
	prompt := &survey.Confirm{Message: "This action is bad OPSEC, are you an adult?"}
	survey.AskOne(prompt, &confirm, nil)
	return confirm
}

// GetAutoAdult - Get the current auto adult setting.
func GetAutoAdult(con *console.SliverClient) bool {
	if con.Settings == nil {
		con.Settings, _ = assets.LoadSettings()
	}
	if con.Settings != nil {
		return con.Settings.AutoAdult
	}
	return false
}
