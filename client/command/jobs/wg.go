package jobs

import (
	"context"

	"github.com/bishopfox/sliver/client/console"
	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/spf13/cobra"
)

// WGListenerCmd - Start a WireGuard listener.
func WGListenerCmd(cmd *cobra.Command, con *console.SliverClient, args []string) {
	lport, _ := cmd.Flags().GetUint32("lport")
	nport, _ := cmd.Flags().GetUint32("nport")
	keyExchangePort, _ := cmd.Flags().GetUint32("key-port")

	con.PrintInfof("Starting Wireguard listener ...\n")
	wg, err := con.Rpc.StartWGListener(context.Background(), &clientpb.WGListenerReq{
		Port:    lport,
		NPort:   nport,
		KeyPort: keyExchangePort,
	})
	if err != nil {
		con.PrintErrorf("%s\n", err)
	} else {
		con.PrintInfof("Successfully started job #%d\n", wg.JobID)
	}
}
