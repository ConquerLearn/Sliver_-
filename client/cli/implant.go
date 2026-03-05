package cli

import (
	"errors"
	"github.com/bishopfox/sliver/client/command"     //包含Sliver客户端的命令处理逻辑
	"github.com/bishopfox/sliver/client/command/use" //用于管理use相关命令
	"github.com/bishopfox/sliver/client/console"     //用于处理Sliver客户端的交互式控制台
	"github.com/bishopfox/sliver/client/constants"   //定义了Sliver客户端使用的常量
	"github.com/rsteube/carapace"                    //一个命令行自动补全库，提供 shell 补全功能
	"github.com/spf13/cobra"                         //流行的 Go 语言命令行框架，用于构建 Sliver 的 CLI 命令结构。
	"github.com/spf13/pflag"                         //增强版的命令行标志（flag）解析库，扩展 Go 标准库的 flag 包功能
)

func implantCmd(con *console.SliverClient) *cobra.Command {
	con.IsCLI = true

	makeCommands := command.SliverCommands(con)
	cmd := makeCommands()
	cmd.Use = constants.ImplantMenu

	// Flags
	implantFlags := pflag.NewFlagSet(constants.ImplantMenu, pflag.ContinueOnError)
	implantFlags.StringP("use", "s", "", "interact with a session")
	cmd.Flags().AddFlagSet(implantFlags)

	// Pre-runners (console setup, connection, etc)
	cmd.PersistentPreRunE, cmd.PersistentPostRunE = makeRunners(cmd, con)

	// Completions
	makeCompleters(cmd, con)

	return cmd
}

func makeRunners(implantCmd *cobra.Command, con *console.SliverClient) (pre, post func(cmd *cobra.Command, args []string) error) {
	startConsole, closeConsole := consoleRunnerCmd(con, false)

	// The pre-run function connects to the server and sets up a "fake" console,
	// so we can have access to active sessions/beacons, and other stuff needed.
	pre = func(_ *cobra.Command, args []string) error {
		startConsole(implantCmd, args)

		// Set the active target.
		target, _ := implantCmd.Flags().GetString("use")
		if target == "" {
			return errors.New("no target implant to run command on")
		}

		session := con.GetSession(target)
		if session != nil {
			con.ActiveTarget.Set(session, nil)
		}

		return nil
	}

	return pre, closeConsole
}

func makeCompleters(cmd *cobra.Command, con *console.SliverClient) {
	comps := carapace.Gen(cmd)

	comps.PreRun(func(cmd *cobra.Command, args []string) {
		cmd.PersistentPreRunE(cmd, args)
	})

	// Bind completers to flags (wrap them to use the same pre-runners)
	command.BindFlagCompletions(cmd, func(comp *carapace.ActionMap) {
		(*comp)["use"] = carapace.ActionCallback(func(c carapace.Context) carapace.Action {
			cmd.PersistentPreRunE(cmd, c.Args)
			return use.SessionIDCompleter(con)
		})
	})
}
