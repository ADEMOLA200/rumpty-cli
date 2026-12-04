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

	table := term.NewTable(w, "DOMAIN", "STATUS", "TXT NAME", "TXT VALUE", "LAST ERROR")
	for i := range domains {
		domain := &domains[i]
		var txtName, txtValue, lastError string
		if domain.Status == "pending" || domain.Status == "failed" {
			txtName = "rumpty-challenge." + domain.DomainName
			txtValue = domain.VerificationTXT
		}
		if domain.Status == "failed" {
			lastError = domain.LastError
		}
		table.Row(
			domain.DomainName,
			term.StatusBadge(w, orDash(domain.Status)),
			orDash(txtName),
			orDash(txtValue),
			orDash(lastError),
		)
	}
	if err := table.Render(); err != nil {
		return err
	}
	_, err = fmt.Fprintln(w, term.Muted(w, term.Plural(len(domains), "domain", "domains")))
	return err
}
