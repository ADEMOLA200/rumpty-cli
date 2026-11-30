package vm_test

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/cloverworks-hq/rumpty-cli/internal/api"
	"github.com/cloverworks-hq/rumpty-cli/internal/api/mocks"
	"github.com/cloverworks-hq/rumpty-cli/internal/app"
	"github.com/cloverworks-hq/rumpty-cli/internal/config"
	"github.com/cloverworks-hq/rumpty-cli/internal/term"
	"github.com/cloverworks-hq/rumpty-cli/internal/vm"
)

func deleteRuntime(mock *mocks.MockClientAPI, errOut io.Writer) *app.Runtime {
	return &app.Runtime{
		Config:    &config.Config{Token: "tok", Workspace: "acme"},
		Streams:   term.Streams{In: strings.NewReader("web-1\n"), Out: io.Discard, ErrOut: errOut},
		APIClient: mock,
	}
}

func TestDelete_refusesWithoutYesWhenNotInteractive(t *testing.T) {
	mock := mocks.NewMockClientAPI(gomock.NewController(t))
	mock.EXPECT().ListVMs(gomock.Any(), "acme").Return([]api.VM{{UID: "vm-1", Slug: "web-1", DisplayStatus: "running"}}, nil)
	// No DeleteVM expectation: calling it fails the test.

	err := vm.Delete(context.Background(), deleteRuntime(mock, io.Discard), "web-1", false)
	require.ErrorContains(t, err, "refusing to delete VM web-1 without confirmation; pass --yes")
}

func TestDelete_withYesDeletesWithoutPrompting(t *testing.T) {
	mock := mocks.NewMockClientAPI(gomock.NewController(t))
	running := api.VM{UID: "vm-1", Slug: "web-1", DisplayStatus: "running"}
	gomock.InOrder(
		mock.EXPECT().ListVMs(gomock.Any(), "acme").Return([]api.VM{running}, nil),
		mock.EXPECT().DeleteVM(gomock.Any(), "acme", "vm-1", gomock.Any()).Return(api.VMOperationResult{OperationID: "op-1", Action: "delete"}, nil),
	)
	mock.EXPECT().GetOperation(gomock.Any(), "acme", "op-1").Return(api.Operation{Status: "succeeded"}, nil).AnyTimes()
	mock.EXPECT().ListVMs(gomock.Any(), "acme").Return([]api.VM{}, nil).AnyTimes()

	errOut := &bytes.Buffer{}
	require.NoError(t, vm.Delete(context.Background(), deleteRuntime(mock, errOut), "web-1", true))
	assert.NotContains(t, errOut.String(), "to confirm")
	assert.Contains(t, errOut.String(), "web-1")
}
