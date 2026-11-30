package vm

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfirmTypedName(t *testing.T) {
	var prompt bytes.Buffer
	require.NoError(t, confirmTypedName(strings.NewReader("web-1\n"), &prompt, "web-1"))
	assert.Contains(t, prompt.String(), "Type web-1 to confirm")

	for _, answer := range []string{"web-2\n", "\n", "WEB-1\n", ""} {
		err := confirmTypedName(strings.NewReader(answer), &bytes.Buffer{}, "web-1")
		require.ErrorContains(t, err, "not deleted", "answer %q", answer)
	}
}
