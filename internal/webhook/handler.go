package webhook

import "net/http"

// RegisterRoutes mounts webhook endpoints onto the router.
func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/webhooks", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte(`{"accepted":true}`))
	})
}
