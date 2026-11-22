package templates

import (
	_ "embed"
	"net/http"
)

//go:embed not-found.html
var notFoundPage []byte

func NotFound(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusNotFound)
	if r.Method != http.MethodHead {
		w.Write(notFoundPage)
	}
}
