package monitor

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/bishopfox/sliver/client/console"
	"github.com/bishopfox/sliver/protobuf/commonpb"
)

// MonitorStopCmd - Stop monitoring threat intel for implants
func MonitorStopCmd(cmd *cobra.Command, con *console.SliverClient, args []string) {
	_, err := con.Rpc.MonitorStop(context.Background(), &commonpb.Empty{})
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}
	con.PrintInfof("Stopped monitoring threat intel platforms for implants hashes\n")
}
