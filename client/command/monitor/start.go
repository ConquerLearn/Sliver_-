package monitor

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/bishopfox/sliver/client/console"
	"github.com/bishopfox/sliver/protobuf/commonpb"
)

// MonitorStartCmd - Start monitoring threat intel for implants
func MonitorStartCmd(cmd *cobra.Command, con *console.SliverClient, args []string) {
	resp, err := con.Rpc.MonitorStart(context.Background(), &commonpb.Empty{})
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}
	if resp != nil && resp.Err != "" {
		con.PrintErrorf("%s\n", resp.Err)
		return
	}
	con.PrintInfof("Started monitoring threat intel platforms for implants hashes\n")
}
