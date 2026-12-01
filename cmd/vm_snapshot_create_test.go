package commands

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/cloverworks-hq/rumpty-cli/internal/app"
	"github.com/cloverworks-hq/rumpty-cli/internal/config"
	"github.com/cloverworks-hq/rumpty-cli/internal/term"
)

func runSnapshotCreate(t *testing.T, handler http.HandlerFunc, args ...string) (string, string, error) {
	t.Helper()
	isolateCreds(t)
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	var out, progress bytes.Buffer
	rt := &app.Runtime{
		Config:  &config.Config{},
		Streams: term.Streams{Out: &out, ErrOut: &progress},
	}
	root := NewRoot(rt)
	root.SetOut(&out)
	root.SetErr(&progress)
	root.SetArgs(append([]string{"--api-url", server.URL, "--token", "test-token", "--ws", "acme", "vm", "snapshot", "create"}, args...))
	err := root.Execute()
	return out.String(), progress.String(), err
}

func TestSnapshotCreate_sendsNameAndWaits(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
	}{
		{name: "explicit", args: []string{"web", "--name", " Before Upgrade "}},
		{name: "automatic", args: []string{"web"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, progress, err := runSnapshotCreate(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "acme", r.Header.Get("X-Workspace-Slug"))
				switch r.Method + " " + r.URL.Path {
				case "GET /v1/vms":
					_, _ = io.WriteString(w, `{"success":true,"data":[{"uid":"vm-1","slug":"web"}]}`)
				case "POST /v1/vms/vm-1/snapshots":
					assert.NotEmpty(t, r.Header.Get("X-Idempotency"))
					var body map[string]string
					assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
					assert.Len(t, body, 1)
					if tc.name == "explicit" {
						assert.Equal(t, "Before Upgrade", body["name"])
					} else {
						assert.Regexp(t, `^snapshot-\d{8}-\d{6}$`, body["name"])
					}
					w.WriteHeader(http.StatusAccepted)
					_, _ = io.WriteString(w, `{"success":true,"data":{"operation_id":"op-1","vm_uid":"vm-1","name":"web","status":"queued"}}`)
				case "GET /v1/operations/op-1":
					_, _ = io.WriteString(w, `{"success":true,"data":{"status":"succeeded","resource_uid":"snap-1"}}`)
				default:
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
					w.WriteHeader(http.StatusNotFound)
				}
			}, tc.args...)
			require.NoError(t, err)
			assert.Contains(t, progress, "Waiting for snapshot")
			if tc.name == "explicit" {
				assert.Contains(t, out, `Created snapshot "Before Upgrade" of web`)
			} else {
				assert.Regexp(t, `Created snapshot "snapshot-\d{8}-\d{6}" of web`, out)
			}
		})
	}
}

func TestSnapshotCreate_rejectsInvalidName(t *testing.T) {
	for name, want := range map[string]string{
		"  ":                     "--name must not be empty",
		strings.Repeat("a", 101): "--name must be at most 100 characters",
	} {
		t.Run(want, func(t *testing.T) {
			_, _, err := runSnapshotCreate(t, func(w http.ResponseWriter, r *http.Request) {
				t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
				w.WriteHeader(http.StatusBadRequest)
			}, "web", "--name", name)
			require.ErrorContains(t, err, want)
			assert.True(t, config.IsUsageError(err))
		})
	}
}
