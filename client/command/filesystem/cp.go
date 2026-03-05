package filesystem

import (
	"context"

	"github.com/bishopfox/sliver/client/console"
	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/bishopfox/sliver/protobuf/sliverpb"
	"github.com/spf13/cobra"
	"google.golang.org/protobuf/proto"
)

func CpCmd(cmd *cobra.Command, con *console.SliverClient, args []string) (err error) {
	session, beacon := con.ActiveTarget.GetInteractive()
	if session == nil && beacon == nil {
		return
	}

	if len(args) != 2 {
		con.PrintErrorf("Please specify a source and destination filename.\n")
		return
	}

	src := args[0]
	dst := args[1]

	cp, err := con.Rpc.Cp(context.Background(), &sliverpb.CpReq{
		Request: con.ActiveTarget.Request(cmd),
		Src:     src,
		Dst:     dst,
	})
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}

	cp.Src, cp.Dst = src, dst

	if cp.Response != nil && cp.Response.Async {
		con.AddBeaconCallback(cp.Response.TaskID, func(task *clientpb.BeaconTask) {
			err = proto.Unmarshal(task.Response, cp)
			if err != nil {
				con.PrintErrorf("Failed to decode response %s\n", err)
				return
			}
		})
		con.PrintAsyncResponse(cp.Response)
	} else {
		PrintCp(cp, con)
	}

	return
}

func PrintCp(cp *sliverpb.Cp, con *console.SliverClient) {
	if cp.Response != nil && cp.Response.Err != "" {
		con.PrintErrorf("%s\n", cp.Response.Err)
		return
	}

	con.PrintInfof("Copied '%s' to '%s' (%d bytes written)\n", cp.Src, cp.Dst, cp.BytesWritten)
}
