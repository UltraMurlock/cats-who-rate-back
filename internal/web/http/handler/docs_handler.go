package handler

import (
	"cats-who-rate-back/docs"
	_ "embed"
	"net/http"
)

//go:embed scalar.html
var scalarPage []byte

type DocsHandler struct {
	page []byte
}

func NewDocsHandler() *DocsHandler {
	return &DocsHandler{page: scalarPage}
}

func (h *DocsHandler) OpenAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	w.Write(docs.Spec)
}
func (h *DocsHandler) Scalar(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(h.page)
}
