package hosts

import (
	"context"

	"github.com/bishopfox/sliver/client/console"
	"github.com/spf13/cobra"
)

// HostsRmCmd - Remove a host from the database.
func HostsRmCmd(cmd *cobra.Command, con *console.SliverClient, args []string) {
	host, err := SelectHost(con)
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}
	_, err = con.Rpc.HostRm(context.Background(), host)
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}
	con.PrintInfof("Removed host from database\n")
}
