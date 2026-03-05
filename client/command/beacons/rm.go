package beacons

import (
	"github.com/spf13/cobra"

	"github.com/bishopfox/sliver/client/console"
)

// BeaconsRmCmd - Display/interact with beacons
func BeaconsRmCmd(cmd *cobra.Command, con *console.SliverClient, args []string) {
	beacon, err := SelectBeacon(con)
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}
	grpcCtx, cancel := con.GrpcContext(cmd)
	defer cancel()
	_, err = con.Rpc.RmBeacon(grpcCtx, beacon)
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}
	con.PrintInfof("Beacon removed (%s)\n", beacon.ID)
}
