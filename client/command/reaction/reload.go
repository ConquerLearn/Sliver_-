package reaction

import (
	"os"

	"github.com/AlecAivazis/survey/v2"
	"github.com/bishopfox/sliver/client/console"
	"github.com/spf13/cobra"
)

// ReactionSaveCmd - Manage reactions to events.
func ReactionReloadCmd(cmd *cobra.Command, con *console.SliverClient, args []string) {
	if _, err := os.Stat(GetReactionFilePath()); os.IsNotExist(err) {
		con.PrintErrorf("Missing reaction file %s\n", GetReactionFilePath())
		return
	}
	confirm := false
	prompt := &survey.Confirm{Message: "Reload reactions from disk?"}
	survey.AskOne(prompt, &confirm)
	if !confirm {
		return
	}

	n, err := LoadReactions()
	if err != nil {
		con.PrintErrorf("Failed to load reactions: %s\n", err)
	}
	con.Println()
	con.PrintInfof("Reloaded %d reactions from disk\n", n)
}
