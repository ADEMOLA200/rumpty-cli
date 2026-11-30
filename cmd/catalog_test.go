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

// runCatalog runs a command with no token and no workspace: the catalog
// endpoints are public.
func runCatalog(t *testing.T, setup func(*mocks.MockClientAPIMockRecorder), args ...string) (string, error) {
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
	root.SetArgs(args)
	err := root.Execute()
	return out.String(), err
}

func testPlans() []api.Plan {
	return []api.Plan{
		{Slug: "ephemeral-trial", Kind: "ephemeral", VCPU: 1, MemoryMiB: 512, DiskGiB: 5, Currency: "USD", DefaultRuntimeMin: 4320, Available: true},
		{Slug: "hourly", Kind: "persistent", VCPU: 1, MemoryMiB: 1024, DiskGiB: 20, HourlyPriceMicros: 4109, Currency: "NGN", Available: true},
		{Slug: "micro", Kind: "persistent", VCPU: 1, MemoryMiB: 1024, DiskGiB: 20, MonthlyPriceCents: 300, Currency: "USD", Available: true},
		{Slug: "retired", Kind: "persistent", VCPU: 8, MemoryMiB: 16384, DiskGiB: 320, MonthlyPriceCents: 5000, Currency: "USD"},
	}
}

func TestPlans_table(t *testing.T) {
	out, err := runCatalog(t, func(m *mocks.MockClientAPIMockRecorder) {
		m.ListPlans(gomock.Any()).Return(testPlans(), nil)
	}, "plans")
	require.NoError(t, err)
	for _, want := range []string{"PLAN", "PRICE", "micro", "1GiB", "20GiB", "$3.00/mo", "ephemeral-trial", "512MiB", "free, deleted after 3 days", "NGN 0.0041/hr"} {
		assert.Contains(t, out, want)
	}
	assert.NotContains(t, out, "retired")
}

func TestPlans_jsonOnlyAvailable(t *testing.T) {
	out, err := runCatalog(t, func(m *mocks.MockClientAPIMockRecorder) {
		m.ListPlans(gomock.Any()).Return(testPlans(), nil)
	}, "plans", "-o", "json")
	require.NoError(t, err)
	assert.Contains(t, out, `"slug": "micro"`)
	assert.Contains(t, out, `"monthly_price_cents": 300`)
	assert.NotContains(t, out, "retired")
}

func TestImages_tableAndJSON(t *testing.T) {
	images := []api.Image{
		{Slug: "ubuntu-2604-lts", Name: "Ubuntu 26.04 LTS", Architecture: "amd64", Enabled: true},
		{Slug: "ubuntu-2204-lts", Name: "Ubuntu 22.04 LTS", Architecture: "amd64"},
	}
	out, err := runCatalog(t, func(m *mocks.MockClientAPIMockRecorder) {
		m.ListImages(gomock.Any()).Return(images, nil)
	}, "images")
	require.NoError(t, err)
	assert.Contains(t, out, "ubuntu-2604-lts")
	assert.Contains(t, out, "Ubuntu 26.04 LTS")
	assert.NotContains(t, out, "ubuntu-2204-lts")

	out, err = runCatalog(t, func(m *mocks.MockClientAPIMockRecorder) {
		m.ListImages(gomock.Any()).Return(images, nil)
	}, "images", "-o", "json")
	require.NoError(t, err)
	assert.Contains(t, out, `"slug": "ubuntu-2604-lts"`)
	assert.NotContains(t, out, "ubuntu-2204-lts")
}

func TestZones_table(t *testing.T) {
	out, err := runCatalog(t, func(m *mocks.MockClientAPIMockRecorder) {
		m.ListZones(gomock.Any()).Return([]api.Zone{{Slug: "olas-closet", Name: "LOS1 (Lagos)", Status: "available", Default: true}}, nil)
	}, "zones")
	require.NoError(t, err)
	for _, want := range []string{"ZONE", "olas-closet", "LOS1 (Lagos)", "available", "yes"} {
		assert.Contains(t, out, want)
	}
}

func TestCatalog_emptyLists(t *testing.T) {
	out, err := runCatalog(t, func(m *mocks.MockClientAPIMockRecorder) {
		m.ListZones(gomock.Any()).Return([]api.Zone{}, nil)
	}, "zones")
	require.NoError(t, err)
	assert.Contains(t, out, "No zones are available")

	out, err = runCatalog(t, func(m *mocks.MockClientAPIMockRecorder) {
		m.ListPlans(gomock.Any()).Return([]api.Plan{}, nil)
	}, "plans", "-o", "json")
	require.NoError(t, err)
	assert.JSONEq(t, `[]`, out)
}

func TestCatalog_reportsAPIError(t *testing.T) {
	out, err := runCatalog(t, func(m *mocks.MockClientAPIMockRecorder) {
		m.ListImages(gomock.Any()).Return(nil, assert.AnError)
	}, "images")
	require.ErrorIs(t, err, assert.AnError)
	assert.Empty(t, out)
}

func TestCatalog_rejectsInvalidOutput(t *testing.T) {
	_, err := runCatalog(t, nil, "plans", "-o", "yaml")
	require.ErrorContains(t, err, "unknown output format")
	assert.True(t, config.IsUsageError(err))
}
