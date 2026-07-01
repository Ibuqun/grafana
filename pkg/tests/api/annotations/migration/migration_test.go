// Package migration holds integration tests for the annotations migration proxy:
// the legacy /api/annotations HTTP API (xorm store) proxying to a standalone
// app-platform annotation API server (postgres store) across migration phases.
//
// The new API runs standalone via the enterprise apiserver (--skip-auth) on
// postgres; the legacy Grafana server runs in-process and proxies to it over
// real HTTP. The proxy's token exchange is replaced with a static exchanger
// (the --skip-auth server ignores the token).
//
// Run with:
//
//	make devenv sources=postgres_tests
//	GRAFANA_TEST_DB=postgres go test -count=1 -v \
//	    -run TestIntegrationAnnotationMigration ./pkg/tests/api/annotations/migration/
package migration

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/grafana/grafana/pkg/infra/db"
	"github.com/grafana/grafana/pkg/services/annotations"
	"github.com/grafana/grafana/pkg/util/testutil"
)

func TestMain(m *testing.M) {
	db.SetupTestDB()
	code := m.Run()
	db.CleanupTestDB()
	// Drop the package-shared postgres database (created outside any single
	// test's t.Cleanup so it outlives them all).
	if sharedDropDB != nil {
		sharedDropDB()
	}
	os.Exit(code)
}

// TestIntegrationAnnotationMigrationOff verifies that with the migration phase
// off, the legacy API reads and writes only the legacy (xorm) store and never
// touches the new API's postgres store.
func TestIntegrationAnnotationMigrationOff(t *testing.T) {
	testutil.SkipIntegrationTestInShortMode(t)

	h := newHarness(t, phaseOff)

	id := h.createAnnotation(t, annotationReq{Text: "off-phase", Tags: []string{"off"}})
	require.NotZero(t, id)

	// Legacy API returns it.
	got := h.getAnnotationByID(t, id)
	require.Equal(t, "off-phase", got.Text)

	// It must NOT be in the new store.
	require.Zero(t, h.newStore.countByLegacyID(t, id), "phase=off must not write to the new store")
	require.Equal(t, 1, h.legacyCount(t), "phase=off must write to the legacy store")
}

// TestIntegrationAnnotationMigrationWriteThrough verifies proxy-writes and
// proxy-all: a create via the legacy API lands in the new postgres store with a
// grafana.app/legacyID label, and the returned legacy int ID resolves back
// through the legacy GET-by-id path (the label round-trip).
func TestIntegrationAnnotationMigrationWriteThrough(t *testing.T) {
	testutil.SkipIntegrationTestInShortMode(t)

	for _, phase := range []migrationPhase{phaseWrites, phaseAll} {
		t.Run(string(phase), func(t *testing.T) {
			h := newHarness(t, phase)

			id := h.createAnnotation(t, annotationReq{Text: "write-through", Tags: []string{"wt"}})
			require.NotZero(t, id)

			// Landed in the new store under its legacy ID.
			require.Equal(t, 1, h.newStore.countByLegacyID(t, id),
				"phase=%s must write through to the new store", phase)

			// Legacy GET-by-id resolves it back via the grafana.app/legacyID label.
			got := h.getAnnotationByID(t, id)
			require.Equal(t, "write-through", got.Text)
			require.Equal(t, id, got.ID)
		})
	}
}

// TestIntegrationAnnotationMigrationReadMerge covers the read paths:
//   - proxy-writes: a list merges new-store results with legacy results, deduped
//     by legacy ID (new store wins).
//   - proxy-all: user annotations come from the new store only; alert annotations
//     (which never migrate) still surface from legacy.
func TestIntegrationAnnotationMigrationReadMerge(t *testing.T) {
	testutil.SkipIntegrationTestInShortMode(t)

	t.Run("proxy-writes merges new and legacy, deduped by legacy ID", func(t *testing.T) {
		h := newHarness(t, phaseWrites)

		// One created through the proxy (lands in the new store)...
		proxied := h.createAnnotation(t, annotationReq{Text: "proxied"})
		// ...and one that only exists in legacy (predates the migration).
		legacyOnly := h.seedLegacyOnly(t, &annotations.Item{Text: "legacy-only"})

		got := h.listAnnotations(t, "")
		ids := idSet(got)
		require.Contains(t, ids, proxied, "proxied annotation should appear")
		require.Contains(t, ids, legacyOnly, "legacy-only annotation should appear via merge")

		// No duplicates: each id appears exactly once.
		require.Len(t, got, len(ids), "merge must not duplicate annotations")
	})

	t.Run("proxy-all serves user annotations from new store and alerts from legacy", func(t *testing.T) {
		h := newHarness(t, phaseAll)

		userAnno := h.createAnnotation(t, annotationReq{Text: "user-anno"})
		// Alert annotations never migrate; they live only in legacy.
		alertAnno := h.seedLegacyOnly(t, &annotations.Item{Text: "alert-anno", AlertID: 42})

		// A broad list returns both the new-store user annotation and the legacy alert.
		all := h.listAnnotations(t, "")
		ids := idSet(all)
		require.Contains(t, ids, userAnno, "user annotation should come from the new store")
		require.Contains(t, ids, alertAnno, "alert annotation should still come from legacy")

		// A user-annotation-only query is served purely by the new store, so the
		// legacy alert must not appear.
		userOnly := h.listAnnotations(t, "type=annotation")
		require.Contains(t, idSet(userOnly), userAnno)
		require.NotContains(t, idSet(userOnly), alertAnno, "type=annotation must not include legacy alerts")
	})
}

// TestIntegrationAnnotationMigrationUpdateDeleteFallback verifies that update and
// delete of a record that only exists in legacy (not yet migrated) fall back to
// the legacy store when the new store returns not-found.
func TestIntegrationAnnotationMigrationUpdateDeleteFallback(t *testing.T) {
	testutil.SkipIntegrationTestInShortMode(t)

	for _, phase := range []migrationPhase{phaseWrites, phaseAll} {
		t.Run(string(phase), func(t *testing.T) {
			t.Run("update falls back to legacy", func(t *testing.T) {
				h := newHarness(t, phase)
				id := h.seedLegacyOnly(t, &annotations.Item{Text: "before"})

				h.updateAnnotationText(t, id, "after", nil)

				got := h.getAnnotationByID(t, id)
				require.Equal(t, "after", got.Text)
				// It stayed in legacy; the proxy must not have created it in the new store.
				require.Zero(t, h.newStore.countByLegacyID(t, id),
					"fallback update must not write the record to the new store")
			})

			t.Run("delete falls back to legacy", func(t *testing.T) {
				h := newHarness(t, phase)
				id := h.seedLegacyOnly(t, &annotations.Item{Text: "doomed"})

				h.deleteAnnotation(t, id)

				require.Equal(t, 0, h.legacyCount(t), "record should be gone from legacy")
			})
		})
	}
}

// idSet collects the IDs of the given DTOs.
func idSet(items []*annotations.ItemDTO) map[int64]bool {
	set := make(map[int64]bool, len(items))
	for _, it := range items {
		set[it.ID] = true
	}
	return set
}
