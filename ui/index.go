package main

import (
	_ "embed"
	"html/template"
	"log/slog"
	"net/http"
)

//go:embed templates/index.html
var indexHTML string

var indexTmpl = template.Must(template.New("index").Parse(indexHTML))

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	slog.Info("request", "method", r.Method, "path", r.URL.Path)
	if err := indexTmpl.Execute(w, nil); err != nil {
		slog.Error("template error", "error", err)
	}
}
