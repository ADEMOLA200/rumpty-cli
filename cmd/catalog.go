package commands

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/cloverworks-hq/rumpty-cli/internal/app"
	"github.com/cloverworks-hq/rumpty-cli/internal/term"
	"github.com/cloverworks-hq/rumpty-cli/internal/vm"
)

func newPlansCmd(rt *app.Runtime) *cobra.Command {
	return newCatalogCmd("plans", "List VM plans with their size and monthly price",
		"Pass a value from the PLAN column to `rumpty vm create --plan`.", vm.Plans, rt)
}

func newImagesCmd(rt *app.Runtime) *cobra.Command {
	return newCatalogCmd("images", "List the OS images VMs can boot from",
		"Pass a value from the IMAGE column to `rumpty vm create --image`.", vm.Images, rt)
}

func newZonesCmd(rt *app.Runtime) *cobra.Command {
	return newCatalogCmd("zones", "List the zones VMs can be created in",
		"Pass a value from the ZONE column to `rumpty vm create --zone`; without it the default zone is used.", vm.Zones, rt)
}

func newCatalogCmd(use, short, long string, run func(context.Context, *app.Runtime, term.OutputFormat) error, rt *app.Runtime) *cobra.Command {
	var output string
	cmd := &cobra.Command{
		Use:     use,
		Short:   short,
		Long:    short + ". " + long,
		Example: "  rumpty " + use + "\n  rumpty " + use + " -o json",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			format, err := outputFormat(output)
			if err != nil {
				return err
			}
			return run(cmd.Context(), rt, format)
		},
	}
	addOutputFlag(cmd, &output)
	return cmd
}
