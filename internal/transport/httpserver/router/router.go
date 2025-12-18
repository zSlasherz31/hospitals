package router

import (
	"net/http"

	"hospitals/internal/transport/httpserver/handlers"
)

func NewRouter(optHandler *handlers.OptimizerHandler) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /optimize", optHandler.Optimize)
	return mux
}
