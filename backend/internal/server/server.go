// Package server builds the HTTP handler: the API under /api/v1 and the page at /.
package server

import (
	"io/fs"
	"net/http"

	"github.com/chetansinghsajwan/whetstone/backend/internal/api"
)

// New returns a handler that serves the API from store and the page from assets.
func New(store api.Store, assets fs.FS) http.Handler {
	mux := http.NewServeMux()
	api.HandlerWithOptions(
		api.NewStrictHandler(api.Server{Store: store}, nil),
		api.StdHTTPServerOptions{BaseURL: "/api/v1", BaseRouter: mux},
	)
	mux.Handle("/", http.FileServerFS(assets))
	return mux
}
