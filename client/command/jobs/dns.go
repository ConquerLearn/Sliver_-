package jobs

import (
	"context"
	"strings"

	"github.com/bishopfox/sliver/client/console"
	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/spf13/cobra"
)

// DNSListenerCmd - Start a DNS lisenter.
func DNSListenerCmd(cmd *cobra.Command, con *console.SliverClient, args []string) {
	domainsF, _ := cmd.Flags().GetString("domains")
	domains := strings.Split(domainsF, ",")
	for index, domain := range domains {
		if !strings.HasSuffix(domain, ".") {
			domains[index] += "."
		}
	}

	lhost, _ := cmd.Flags().GetString("lhost")
	lport, _ := cmd.Flags().GetUint32("lport")
	canaries, _ := cmd.Flags().GetBool("no-canaries")
	enforceOTP, _ := cmd.Flags().GetBool("disable-otp")

	con.PrintInfof("Starting DNS listener with parent domain(s) %v ...\n", domains)
	dns, err := con.Rpc.StartDNSListener(context.Background(), &clientpb.DNSListenerReq{
		Domains:    domains,
		Host:       lhost,
		Port:       lport,
		Canaries:   !canaries,
		EnforceOTP: !enforceOTP,
	})
	con.Println()
	if err != nil {
		con.PrintErrorf("%s\n", err)
	} else {
		con.PrintInfof("Successfully started job #%d\n", dns.JobID)
	}
}
