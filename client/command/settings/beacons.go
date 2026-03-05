package settings

import (
	"github.com/bishopfox/sliver/client/assets"
	"github.com/bishopfox/sliver/client/console"
	"github.com/spf13/cobra"
)

// SettingsBeaconsAutoResultCmd - The client settings command.
func SettingsBeaconsAutoResultCmd(cmd *cobra.Command, con *console.SliverClient, args []string) {
	var err error
	if con.Settings == nil {
		con.Settings, err = assets.LoadSettings()
		if err != nil {
			con.PrintErrorf("%s\n", err)
			return
		}
	}
	con.Settings.BeaconAutoResults = !con.Settings.BeaconAutoResults
	con.PrintInfof("Beacon Auto Result = %v\n", con.Settings.BeaconAutoResults)
}
