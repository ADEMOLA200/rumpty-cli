package commands

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/cloverworks-hq/rumpty-cli/internal/api"
	"github.com/cloverworks-hq/rumpty-cli/internal/api/mocks"
	"github.com/cloverworks-hq/rumpty-cli/internal/config"
)

func runSSHKeyList(t *testing.T, setup func(*mocks.MockClientAPIMockRecorder), args ...string) (string, error) {
	t.Helper()
	isolateCreds(t)
	rt, mock := newRuntime(t, &config.Config{})
	if setup != nil {
		setup(mock.EXPECT())
	}
	var out bytes.Buffer
	rt.Streams.Out = &out
	root := NewRoot(rt)
	root.SetOut(&out)
	root.SetArgs(append([]string{"--token", "tok", "ssh-key", "ls"}, args...))
	err := root.Execute()
	return out.String(), err
}

func TestSSHKeyList_output(t *testing.T) {
	keys := []api.SSHKey{{UID: "key-1", Name: "Dev Laptop", Fingerprint: "SHA256:abc"}}
	for _, tc := range []struct {
		name     string
		args     []string
		keys     []api.SSHKey
		want     []string
		wantJSON string
	}{
		{name: "table", keys: keys, want: []string{"NAME", "UID", "FINGERPRINT", "Dev Laptop", "key-1", "SHA256:abc"}},
		{name: "json", args: []string{"-o", "json"}, keys: keys, wantJSON: `[{"uid":"key-1","name":"Dev Laptop","fingerprint":"SHA256:abc"}]`},
		{name: "empty table", keys: []api.SSHKey{}, want: []string{"No SSH keys on your account yet. Run rumpty ssh-key add to add one."}},
		{name: "empty json", args: []string{"-o", "json"}, keys: []api.SSHKey{}, wantJSON: `[]`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, err := runSSHKeyList(t, func(m *mocks.MockClientAPIMockRecorder) {
				m.ListSSHKeys(gomock.Any(), "acme").Return(tc.keys, nil)
			}, append([]string{"--ws", "acme"}, tc.args...)...)
			require.NoError(t, err)
			if tc.wantJSON != "" {
				assert.JSONEq(t, tc.wantJSON, out)
			}
			for _, want := range tc.want {
				assert.Contains(t, out, want)
			}
		})
	}
}

func TestSSHKeyList_rejectsInvalidOutput(t *testing.T) {
	_, err := runSSHKeyList(t, nil, "--ws", "acme", "-o", "yaml")
	require.ErrorContains(t, err, "unknown output format")
	assert.True(t, config.IsUsageError(err))
}

func TestSSHKeyList_requiresWorkspace(t *testing.T) {
	out, err := runSSHKeyList(t, nil)
	require.ErrorContains(t, err, "--ws")
	assert.True(t, config.IsUsageError(err))
	assert.Empty(t, out)
}

func TestSSHKeyList_reportsAPIError(t *testing.T) {
	out, err := runSSHKeyList(t, func(m *mocks.MockClientAPIMockRecorder) {
		m.ListSSHKeys(gomock.Any(), "acme").Return(nil, assert.AnError)
	}, "--ws", "acme")
	require.ErrorIs(t, err, assert.AnError)
	assert.Empty(t, out)
}
