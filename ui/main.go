package main

import (
	"log"
	"log/slog"
	"net/http"
	"os"

	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	// Build a Kubernetes client. InClusterConfig works when running as a pod;
	// it falls back to KUBECONFIG for local development.
	cfg, err := rest.InClusterConfig()
	if err != nil {
		cfg, err = clientcmd.BuildConfigFromFlags("", clientcmd.RecommendedHomeFile)
		if err != nil {
			log.Fatal("cannot build kubeconfig: ", err)
		}
	}

	// dynamic.NewForConfig gives us an untyped client that can work with any
	// Kubernetes resource, including CRDs, without needing generated clientsets.
	// We use it here instead of controller-runtime because we only need basic
	// CRUD — no reconcile loop, no caching, no manager overhead.
	k8s, err := dynamic.NewForConfig(cfg)
	if err != nil {
		log.Fatal("cannot create kubernetes client: ", err)
	}

	harborURL := os.Getenv("HARBOR_URL")
	if harborURL == "" {
		harborURL = "https://harbor.lizardnode.com"
	}

	harborToken := os.Getenv("HARBOR_TOKEN")

	server := &Server{
		k8s:         k8s,
		harborURL:   harborURL,
		harborToken: harborToken,
	}

	http.HandleFunc("/", server.handleIndex)
	http.HandleFunc("/api/colourwaves", server.handleColourWaves)
	http.HandleFunc("/api/colourwaves/patch", server.handlePatch)
	http.HandleFunc("/api/tags", server.handleTags)

	slog.Info("starting colourwave UI", "addr", ":8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
