package slip

import "net/http"

// RegisterRoutes mounts slip domain endpoints onto the router.
func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/slips", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"items":[]}`))
	})
}
