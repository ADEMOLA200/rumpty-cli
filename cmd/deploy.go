package commands

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/cloverworks-hq/rumpty-cli/internal/app"
	"github.com/cloverworks-hq/rumpty-cli/internal/config"
	"github.com/cloverworks-hq/rumpty-cli/internal/deploy"
	"github.com/cloverworks-hq/rumpty-cli/internal/term"
)

func newDeployCmd(rt *app.Runtime) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "deploy",
		Short: "Inspect your deployments",
		Long:  "List and inspect the deployments running on RumptyCloud.",
		Example: `  rumpty deploy ls
  rumpty deploy logs my-app`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				return config.NewUsageError("unknown command %q for %q", args[0], "rumpty deploy")
			}
			return cmd.Help()
		},
	}
	cmd.AddCommand(newDeployLsCmd(rt), newDeployRunsCmd(rt), newDeployLogsCmd(rt))
	return cmd
}

func newDeployLsCmd(rt *app.Runtime) *cobra.Command {
	var output string
	cmd := &cobra.Command{
		Use:   "ls",
		Short: "List deployments",
		Example: `  rumpty deploy ls
  rumpty deploy ls -o json`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := rt.Config.ValidateForSSH(); err != nil {
				return config.NewUsageError("%v", err)
			}
			format, err := term.ParseOutputFormat(output)
			if err != nil {
				return config.NewUsageError("%v", err)
			}
			return deploy.Ls(cmd.Context(), rt, format)
		},
	}
	addOutputFlag(cmd, &output)
	return cmd
}

func newDeployLogsCmd(rt *app.Runtime) *cobra.Command {
	var output, run string
	var follow, appOutput bool
	cmd := &cobra.Command{
		Use:   "logs <deployment>",
		Short: "Show a deployment's build and deploy log, or its app's output",
		Long: `Show the build and deploy log of a deployment's latest run, or of an earlier run with --run.
--follow keeps printing new lines until the run finishes, and exits 1 if it failed or was canceled. With -o json it prints one JSON object per line.
--app shows what the running app writes to stdout and stderr (the last 100 lines, then new ones) until Ctrl-C.
The deployment can be given by name, slug or uid.`,
		Example: `  rumpty deploy logs my-app
  rumpty deploy logs my-app --follow
  rumpty deploy logs my-app --app
  rumpty deploy logs my-app --run 01a1edf7-2a97
  rumpty deploy logs my-app -o json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			format, err := outputFormat(output)
			if err != nil {
				return err
			}
			if appOutput && run != "" {
				return config.NewUsageError("--app shows the running app's output; it can't be combined with --run")
			}
			if err := rt.Config.ValidateForSSH(); err != nil {
				return config.NewUsageError("%v", err)
			}
			if !appOutput && !follow {
				return deploy.Logs(cmd.Context(), rt, args[0], run, format)
			}
			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			if appOutput {
				err = deploy.FollowApp(ctx, rt, args[0], format)
			} else {
				err = deploy.FollowRun(ctx, rt, args[0], run, format)
			}
			if ctx.Err() != nil && errors.Is(err, context.Canceled) {
				return nil
			}
			return err
		},
	}
	cmd.Flags().StringVar(&run, "run", "", "Run id from `rumpty deploy runs`, or its first 8+ characters (default: the latest run)")
	cmd.Flags().BoolVarP(&follow, "follow", "f", false, "Keep printing new lines until the run finishes")
	cmd.Flags().BoolVar(&appOutput, "app", false, "Show the running app's output instead of the build log (until Ctrl-C)")
	addOutputFlag(cmd, &output)
	return cmd
}

func newDeployRunsCmd(rt *app.Runtime) *cobra.Command {
	var output string
	cmd := &cobra.Command{
		Use:   "runs <deployment>",
		Short: "List a deployment's builds and deploys, newest first",
		Example: `  rumpty deploy runs my-app
  rumpty deploy runs my-app -o json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			format, err := outputFormat(output)
			if err != nil {
				return err
			}
			if err := rt.Config.ValidateForSSH(); err != nil {
				return config.NewUsageError("%v", err)
			}
			return deploy.Runs(cmd.Context(), rt, args[0], format)
		},
	}
	addOutputFlag(cmd, &output)
	return cmd
}
