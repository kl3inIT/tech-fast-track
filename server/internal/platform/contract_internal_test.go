package platform

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

// huma builds each OpenAPI document on the first request that asks for it,
// into a variable the handler shares without a lock (huma v2.40.0 api.go:559-567).
func TestContractFirstRequestsDoNotRace(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	NewAPI(mux)
	WarmContract(mux)

	var wg sync.WaitGroup

	for range 8 {
		wg.Go(func() {
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, APIPrefix+"/openapi.json", nil))

			if rec.Code != http.StatusOK {
				t.Errorf("status %d, want 200", rec.Code)
			}
		})
	}

	wg.Wait()
}
