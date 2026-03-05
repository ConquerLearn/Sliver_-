package filesystem

import (
	"context"

	"github.com/bishopfox/sliver/client/console"
	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/bishopfox/sliver/protobuf/sliverpb"
	"github.com/spf13/cobra"
	"google.golang.org/protobuf/proto"
)

// ChmodCmd - Change the permissions of a file on the remote file system.
func ChmodCmd(cmd *cobra.Command, con *console.SliverClient, args []string) {
	session, beacon := con.ActiveTarget.GetInteractive()
	if session == nil && beacon == nil {
		return
	}

	filePath := args[0]

	if filePath == "" {
		con.PrintErrorf("Missing parameter: file or directory name\n")
		return
	}

	fileMode := args[1]

	if fileMode == "" {
		con.PrintErrorf("Missing parameter: file permissions (mode)\n")
		return
	}

	recursive, _ := cmd.Flags().GetBool("recursive")

	chmod, err := con.Rpc.Chmod(context.Background(), &sliverpb.ChmodReq{
		Request:   con.ActiveTarget.Request(cmd),
		Path:      filePath,
		FileMode:  fileMode,
		Recursive: recursive,
	})
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}
	if chmod.Response != nil && chmod.Response.Async {
		con.AddBeaconCallback(chmod.Response.TaskID, func(task *clientpb.BeaconTask) {
			err = proto.Unmarshal(task.Response, chmod)
			if err != nil {
				con.PrintErrorf("Failed to decode response %s\n", err)
				return
			}
			PrintChmod(chmod, con)
		})
		con.PrintAsyncResponse(chmod.Response)
	} else {
		PrintChmod(chmod, con)
	}
}

// PrintChmod - Print the chmod response.
func PrintChmod(chmod *sliverpb.Chmod, con *console.SliverClient) {
	if chmod.Response != nil && chmod.Response.Err != "" {
		con.PrintErrorf("%s\n", chmod.Response.Err)
		return
	}
	con.PrintInfof("%s\n", chmod.Path)
}
