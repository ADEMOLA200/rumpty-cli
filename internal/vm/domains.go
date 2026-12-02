package vm

import (
	"context"
	"fmt"
	"strings"

	"github.com/cloverworks-hq/rumpty-cli/internal/app"
	"github.com/cloverworks-hq/rumpty-cli/internal/term"
)

func ListDomains(ctx context.Context, rt *app.Runtime, ref string, format term.OutputFormat) error {
	spin := term.StartLoading(rt.ErrOut(), "Loading custom domains for "+ref)
	defer spin.Stop()
	target, err := Find(ctx, rt, ref)
	if err != nil {
		return err
	}

	workspace := strings.TrimSpace(rt.Config.Workspace)
	domains, err := rt.API().ListVMCustomDomains(ctx, workspace, target.UID)
	if err != nil {
		return fmt.Errorf("list custom domains for %s: %w", target.Slug, err)
	}
	spin.Stop()
	w := rt.Streams.Out
	if format == term.OutputJSON {
		return term.WriteJSON(w, domains)
	}
	if len(domains) == 0 {
		_, err := fmt.Fprintf(w, "No custom domains for %s.\n", target.Slug)
		return err
	}

	table := term.NewTable(w, "DOMAIN", "STATUS")
	for i := range domains {
		domain := &domains[i]
		table.Row(domain.DomainName, term.StatusBadge(w, orDash(domain.Status)))
	}
	return table.Render()
}
