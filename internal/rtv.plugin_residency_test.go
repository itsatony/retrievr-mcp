package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestSourceResidency_EveryPluginHasExactlyOneRow pins the one-table contract:
// every built-in plugin's Residency() is its sourceResidency row, and the
// table names no source the registry does not build.
func TestSourceResidency_EveryPluginHasExactlyOneRow(t *testing.T) {
	t.Parallel()
	factories := PluginFactories()
	for id, factory := range factories {
		row, ok := sourceResidency[id]
		require.True(t, ok, "source %q has no row in sourceResidency", id)
		assert.Equal(t, row, defaultConfiguredPlugin(factory).Residency(), "source %q must report its table row", id)
	}
	for id := range sourceResidency {
		_, ok := factories[id]
		assert.True(t, ok, "sourceResidency names %q, which the registry does not build", id)
	}
}

// TestSourceResidency_LinkupIsTheOnlyEUSource pins the owner ruling of
// 2026-11-28: for search, linkup is the only valid EU offering; every other
// source is US or unknown. ⛔ Revert-check: label any other row RegionEU or
// RegionUKAdequacy and this fails.
func TestSourceResidency_LinkupIsTheOnlyEUSource(t *testing.T) {
	t.Parallel()
	var eu []string
	for _, e := range Catalogue() {
		if e.Region.IsEU() {
			eu = append(eu, e.ID)
		}
		if e.ID == SourceLinkup {
			assert.Equal(t, RegionEU, e.Region)
			assert.Equal(t, DPASigned, e.DPAStatus)
			continue
		}
		assert.Contains(t, []Region{RegionUS, RegionUnknown}, e.Region,
			"source %q must be US or unknown (owner ruling 2026-11-28)", e.ID)
	}
	assert.Equal(t, []string{SourceLinkup}, eu)
}

// TestSourceResidency_UnknownIDIsNeverEU — a source with no row cannot pass an EU gate.
func TestSourceResidency_UnknownIDIsNeverEU(t *testing.T) {
	t.Parallel()
	tag := residencyOf("not-a-source")
	assert.Equal(t, RegionUnknown, tag.Region)
	assert.False(t, tag.Region.IsEU())
}
