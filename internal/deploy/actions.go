package deploy

import (
	"context"
	"fmt"
	"strings"

	"github.com/cloverworks-hq/rumpty-cli/internal/api"
	"github.com/cloverworks-hq/rumpty-cli/internal/app"
	"github.com/cloverworks-hq/rumpty-cli/internal/term"
)

// Redeploy rebuilds and deploys a deployment's branch. With follow it streams
// the new run's log until it finishes.
func Redeploy(ctx context.Context, rt *app.Runtime, ref string, follow bool, format term.OutputFormat) error {
	w := errOut(rt)
	spin := term.StartLoading(w, "Starting a deploy of "+strings.TrimSpace(ref))
	deployment, err := Find(ctx, rt, ref)
	if err != nil {
		spin.Stop()
		return err
	}
	op, err := rt.API().Redeploy(ctx, strings.TrimSpace(rt.Config.Workspace), deployment.UID, api.NewIdempotencyKey())
	spin.Stop()
	if err != nil {
		return err
	}
	fmt.Fprintln(w, term.Success(w, "Deploying "+deployment.Slug+runSuffix(&op)))
	if !follow {
		fmt.Fprintln(w, term.Muted(w, "Watch it with: rumpty deploy logs "+deployment.Slug+" -f"))
		return nil
	}
	run := ""
	if op.Run != nil {
		run = op.Run.UID
	}
	return FollowRun(ctx, rt, deployment.UID, run, format)
}

// Restart restarts the running app without rebuilding it.
func Restart(ctx context.Context, rt *app.Runtime, ref string) error {
	w := errOut(rt)
	spin := term.StartLoading(w, "Restarting "+strings.TrimSpace(ref))
	deployment, err := Find(ctx, rt, ref)
	if err != nil {
		spin.Stop()
		return err
	}
	_, err = rt.API().RestartDeployment(ctx, strings.TrimSpace(rt.Config.Workspace), deployment.UID, api.NewIdempotencyKey())
	spin.Stop()
	if err != nil {
		return err
	}
	fmt.Fprintln(w, term.Success(w, "Restart of "+deployment.Slug+" queued"))
	fmt.Fprintln(w, term.Muted(w, "See the app's output with: rumpty deploy logs "+deployment.Slug+" --app"))
	return nil
}
