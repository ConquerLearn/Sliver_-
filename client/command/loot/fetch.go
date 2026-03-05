package loot

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/bishopfox/sliver/client/console"
)

// LootFetchCmd - Display the contents of or download a piece of loot
func LootFetchCmd(cmd *cobra.Command, con *console.SliverClient, args []string) {
	loot, err := SelectLoot(cmd, con.Rpc)
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}
	loot, err = con.Rpc.LootContent(context.Background(), loot)
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}
	PrintLootFile(loot, con)

	if save, _ := cmd.Flags().GetString("save"); save != "" {
		savedTo, err := saveLootToDisk(cmd, loot)
		if err != nil {
			con.PrintErrorf("Failed to save loot %s\n", err)
		}
		if savedTo != "" {
			con.PrintInfof("Saved loot to %s\n", savedTo)
		}
	}
}
