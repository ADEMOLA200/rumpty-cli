package term

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"
)

// OutputFormat selects how list commands print their results.
type OutputFormat string

const (
	OutputTable OutputFormat = "table"
	OutputJSON  OutputFormat = "json"
)

// ParseOutputFormat validates the value of an --output flag.
func ParseOutputFormat(s string) (OutputFormat, error) {
	switch f := OutputFormat(strings.ToLower(strings.TrimSpace(s))); f {
	case "", OutputTable:
		return OutputTable, nil
	case OutputJSON:
		return OutputJSON, nil
	default:
		return "", fmt.Errorf("unknown output format %q; use table or json", s)
	}
}

// WriteJSON prints v as indented JSON.
func WriteJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// Plural returns n followed by one when n is 1 and by many otherwise,
// such as "1 VM" or "3 VMs".
func Plural(n int, one, many string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, one)
	}
	return fmt.Sprintf("%d %s", n, many)
}

// Elapsed returns d rounded to the second, such as "4s" or "1m05s", for the
// time an action took.
func Elapsed(d time.Duration) string {
	d = d.Round(time.Second)
	if d < time.Minute {
		return fmt.Sprintf("%ds", int(d.Seconds()))
	}
	return fmt.Sprintf("%dm%02ds", int(d.Minutes()), int(d.Seconds())%60)
}

// Summary prints a faint footer line such as "7 VMs · 6 running" on terminals.
// Piped output gets no footer so it stays easy to parse.
func Summary(w io.Writer, parts ...string) {
	if !colorEnabled(w) || len(parts) == 0 {
		return
	}
	_, _ = fmt.Fprintf(w, "\n%s\n", Muted(w, strings.Join(parts, " · ")))
}
