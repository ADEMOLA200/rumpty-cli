package term_test

import (
	"testing"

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
