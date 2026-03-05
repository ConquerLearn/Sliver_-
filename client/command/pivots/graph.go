package pivots

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/bishopfox/sliver/client/console"
	"github.com/bishopfox/sliver/protobuf/commonpb"
	"github.com/spf13/cobra"
)

// PivotsGraphCmd - Display pivots for all sessions.
func PivotsGraphCmd(cmd *cobra.Command, con *console.SliverClient, args []string) {
	graph, err := con.Rpc.PivotGraph(context.Background(), &commonpb.Empty{})
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}

	data, err := json.MarshalIndent(graph.Children, "", "  ")
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}

	fmt.Printf("%s\n", string(data))
}
