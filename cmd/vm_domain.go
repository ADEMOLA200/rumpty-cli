package commands

import (
	"github.com/spf13/cobra"

	"github.com/cloverworks-hq/rumpty-cli/internal/app"
	"github.com/cloverworks-hq/rumpty-cli/internal/config"
	"github.com/cloverworks-hq/rumpty-cli/internal/vm"
)

func newVMDomainCmd(rt *app.Runtime) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "domain",
		Short: "Manage a VM's custom domains",
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				return config.NewUsageError("unknown command %q for %q", args[0], "rumpty vm domain")
			}
			return cmd.Help()
		},
	}
	cmd.AddCommand(newVMDomainListCmd(rt))
	return cmd
}

func newVMDomainListCmd(rt *app.Runtime) *cobra.Command {
	var output string
	cmd := &cobra.Command{
		Use:               "ls <vm>",
		Short:             "List custom domains and their verification status",
		Example:           "  rumpty vm domain ls web-1 --ws acme -o json",
		Args:              exactArgs(1, "missing VM name"),
		ValidArgsFunction: completeVMNames(rt),
		RunE: func(cmd *cobra.Command, args []string) error {
			format, err := outputFormat(output)
			if err != nil {
				return err
			}
			if err := rt.Config.ValidateForSSH(); err != nil {
				return config.NewUsageError("%v", err)
			}
			return vm.ListDomains(cmd.Context(), rt, args[0], format)
		},
	}
	addOutputFlag(cmd, &output)
	return cmd
}
