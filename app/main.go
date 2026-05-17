package main

import (
	_ "embed"
	"html/template"
	"log"
	"log/slog"
	"net/http"
	"os"
)

//go:embed templates/index.html
var indexTemplate string

type AppConfig struct {
	Colour   string
	Hostname string
	Version  string
}

func main() {
	// JSON structured logs is easier for Loki/FluentBit to parse than the
	// default logfmt
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	version := os.Getenv("VERSION")
	if version == "" {
		version = "unknown"
	}

	colour := os.Getenv("COLOUR")
	if colour == "" {
		colour = "#cccccc"
	}

	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}

	tmpl := template.Must(template.New("page").Parse(indexTemplate))

	config := AppConfig{
		Colour:   colour,
		Hostname: hostname,
		Version:  version,
	}

	http.HandleFunc("/", HelloServer(config, tmpl))
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}

func HelloServer(config AppConfig, tmpl *template.Template) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slog.Info("request received",
			"method", r.Method,
			"path", r.URL.Path,
			"remote_addr", r.RemoteAddr)

		if err := tmpl.Execute(w, config); err != nil {
			slog.Error("template execution failed", "error", err)
		}
	}
}
