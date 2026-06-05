package http

import (
	"example/sub-manager/internal/transport/http/handler"
	"net/http"
)

func NewRouter(h *handler.SubscriptionHandler) *http.ServeMux {
	mux := http.NewServeMux()

	fileServer := http.FileServer(http.Dir("docs"))
	mux.Handle("GET /docs/", http.StripPrefix("/docs/", fileServer))

	mux.HandleFunc("GET /subscriptions/summary", h.Summary)

	mux.HandleFunc("POST /subscriptions", h.Create)
	mux.HandleFunc("GET /subscriptions/{id}", h.GetByID)
	mux.HandleFunc("PATCH /subscriptions/{id}", h.Update)
	mux.HandleFunc("DELETE /subscriptions/{id}", h.Delete)

	mux.HandleFunc("GET /subscriptions", h.List)

	return mux
}
