package loot

import (
	"context"

	"github.com/AlecAivazis/survey/v2"
	"github.com/spf13/cobra"

	"github.com/bishopfox/sliver/client/console"
	"github.com/bishopfox/sliver/protobuf/clientpb"
)

// LootRenameCmd - Rename a piece of loot
func LootRenameCmd(cmd *cobra.Command, con *console.SliverClient, args []string) {
	loot, err := SelectLoot(cmd, con.Rpc)
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}
	oldName := loot.Name
	newName := ""
	prompt := &survey.Input{Message: "Enter new name: "}
	survey.AskOne(prompt, &newName)

	loot, err = con.Rpc.LootUpdate(context.Background(), &clientpb.Loot{
		ID:   loot.ID,
		Name: newName,
	})
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}
	con.PrintInfof("Renamed %s -> %s\n", oldName, loot.Name)
}
