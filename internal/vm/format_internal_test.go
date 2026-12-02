package vm

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPrettyImage(t *testing.T) {
	t.Parallel()
	assert.Equal(t, "Ubuntu 26.04", prettyImage("ubuntu-2604-lts"))
	assert.Equal(t, "Ubuntu 24.04", prettyImage("ubuntu-2404-lts"))
	assert.Equal(t, "Ubuntu 26.04 Desktop", prettyImage("ubuntu-2604-desktop"))
	assert.Equal(t, "debian-12", prettyImage("debian-12"))
	assert.Equal(t, "—", prettyImage("—"))
}
