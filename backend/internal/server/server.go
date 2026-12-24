// Package server builds the HTTP handler: the API under /api/v1 and the page at /.
package server

import (
	"io/fs"
	"net/http"

	"github.com/chetansinghsajwan/whetstone/backend/internal/api"
)

// New returns a handler that serves the API from store and the page from assets. The API needs the
// bearer token. The page does not: it holds no data and asks for the token itself.
func New(store api.Store, assets fs.FS, token string) http.Handler {
	apiMux := http.NewServeMux()
	api.HandlerWithOptions(
		api.NewStrictHandler(api.Server{Store: store}, nil),
		api.StdHTTPServerOptions{BaseURL: "/api/v1", BaseRouter: apiMux},
	)
	mux := http.NewServeMux()
	mux.Handle("/api/", requireToken(token, apiMux))
	mux.Handle("/", http.FileServerFS(assets))
	return mux
}
