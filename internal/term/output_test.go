package term_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/cloverworks-hq/rumpty-cli/internal/term"
)

func TestPlural(t *testing.T) {
	tests := []struct {
		n    int
		want string
	}{
		{0, "0 VMs"},
		{1, "1 VM"},
		{2, "2 VMs"},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.want, term.Plural(tt.n, "VM", "VMs"))
	}
}

func TestElapsed(t *testing.T) {
	tests := []struct {
		d    time.Duration
		want string
	}{
		{0, "0s"},
		{200 * time.Millisecond, "0s"},
		{4 * time.Second, "4s"},
		{12400 * time.Millisecond, "12s"},
		{59 * time.Second, "59s"},
		{59500 * time.Millisecond, "1m00s"},
		{65 * time.Second, "1m05s"},
		{64 * time.Second, "1m04s"},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.want, term.Elapsed(tt.d), tt.d.String())
	}
}
