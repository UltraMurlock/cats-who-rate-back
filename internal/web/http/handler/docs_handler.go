package handler

import (
	_ "embed"
	"net/http"
	"unnamed-app-back/docs"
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
