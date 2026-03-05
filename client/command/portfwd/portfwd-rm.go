package portfwd

import (
	"github.com/bishopfox/sliver/client/console"
	"github.com/bishopfox/sliver/client/core"
	"github.com/spf13/cobra"
)

// PortfwdRmCmd - Remove an existing tunneled port forward.
func PortfwdRmCmd(cmd *cobra.Command, con *console.SliverClient, args []string) {
	portfwdID, _ := cmd.Flags().GetInt("id")
	if portfwdID < 1 {
		con.PrintErrorf("Must specify a valid portfwd id\n")
		return
	}
	found := core.Portfwds.Remove(portfwdID)
	if !found {
		con.PrintErrorf("No portfwd with id %d\n", portfwdID)
	} else {
		con.PrintInfof("Removed portfwd\n")
	}
}
