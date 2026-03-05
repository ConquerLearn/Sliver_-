package generate

import (
	"os"

	"github.com/bishopfox/sliver/client/console"
	"github.com/spf13/cobra"
)

// ProfilesGenerateCmd - Generate an implant binary based on a profile.
func ProfilesGenerateCmd(cmd *cobra.Command, con *console.SliverClient, args []string) {
	var name string
	if len(args) > 0 {
		name = args[0]
	}

	if name == "" {
		con.PrintErrorf("No profile name specified\n")
		return
	}
	save, _ := cmd.Flags().GetString("save")
	if save == "" {
		save, _ = os.Getwd()
	}
	profile := GetImplantProfileByName(name, con)
	if profile != nil {
		// If SGN is explicitly disabled, make sure this compilation reflects that despite whatever is set in the profile
		if SGNDisabled, _ := cmd.Flags().GetBool("disable-sgn"); SGNDisabled {
			profile.Config.SGNEnabled = !SGNDisabled
		}
		_, err := compile(name, profile.Config, save, con)
		if err != nil {
			return
		}
	} else {
		con.PrintErrorf("No profile with name '%s'", name)
	}
}
