package hosts

import (
	"context"

	"github.com/bishopfox/sliver/client/console"
	"github.com/spf13/cobra"
)

// HostsIOCRmCmd - Remove a host from the database.
func HostsIOCRmCmd(cmd *cobra.Command, con *console.SliverClient, args []string) {
	host, err := SelectHost(con)
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}
	ioc, err := SelectHostIOC(host, con)
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}
	_, err = con.Rpc.HostIOCRm(context.Background(), ioc)
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}
	con.PrintInfof("Removed IOC from database\n")
}
