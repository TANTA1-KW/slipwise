package auth

import "net/http"

// RegisterRoutes mounts authentication endpoints onto the router.
func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/auth/me", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"authenticated":false}`))
	})
}
