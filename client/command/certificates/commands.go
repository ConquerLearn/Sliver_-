package certificates

import (
	"github.com/bishopfox/sliver/client/command/flags"
	"github.com/bishopfox/sliver/client/command/help"
	"github.com/bishopfox/sliver/client/console"
	consts "github.com/bishopfox/sliver/client/constants"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

func Commands(con *console.SliverClient) []*cobra.Command {
	certificatesCmd := &cobra.Command{
		Use:   consts.CertificatesStr,
		Short: "Certificate management",
		Long:  help.GetHelpFor([]string{consts.CertificatesStr}),
		Run: func(cmd *cobra.Command, args []string) {
			CertificateInfoCmd(cmd, con, args)
		},
		GroupID: consts.GenericHelpGroup,
	}
	flags.Bind(consts.CertificatesStr, false, certificatesCmd, func(f *pflag.FlagSet) {
		f.BoolP("mtls", "m", false, "Show MTLS certificates")
		f.BoolP("https", "p", false, "Show HTTPS certificates")
		f.BoolP("implant", "i", false, "Show implant certificates")
		f.BoolP("server", "s", false, "Show server certificates")
		f.StringP("cn", "c", "", "Show certificate information for a provided common name")
	})

	return []*cobra.Command{
		certificatesCmd,
	}
}
