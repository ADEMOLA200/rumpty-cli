package commands

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/cloverworks-hq/rumpty-cli/internal/config"
)

func TestK8sCreate_rejectsWorkerCountOutsideRange(t *testing.T) {
	for _, n := range []string{"0", "-1", "4"} {
		t.Run(n, func(t *testing.T) {
			_, err := runLB(t, nil, "k8s", "create", "staging", "--workers", n)
			require.Error(t, err)
			assert.True(t, config.IsUsageError(err), err)
			assert.Contains(t, err.Error(), "--workers must be between 1 and 3")
		})
	}
}
