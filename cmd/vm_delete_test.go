package commands

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/cloverworks-hq/rumpty-cli/internal/api"
	"github.com/cloverworks-hq/rumpty-cli/internal/config"
)

func TestVMDelete_needsYesWithoutATerminal(t *testing.T) {
	isolateCreds(t)
	rt, mock := newRuntime(t, &config.Config{})
	mock.EXPECT().ListVMs(gomock.Any(), "acme").Return([]api.VM{{UID: "vm-1", Slug: "web-1", DisplayStatus: "running"}}, nil)
	root := NewRoot(rt)
	root.SetArgs([]string{"--token", "tok", "--ws", "acme", "vm", "delete", "web-1"})
	require.ErrorContains(t, root.Execute(), "pass --yes")
}
