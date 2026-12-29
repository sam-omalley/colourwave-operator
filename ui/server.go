package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/dynamic"
)

// colourWaveGVR identifies the ColourWave CRD to the dynamic client.
// Group/Version/Resource is how Kubernetes identifies any resource type.
var colourWaveGVR = schema.GroupVersionResource{
	Group:    "colourwave.lizardnode.com",
	Version:  "v1alpha1",
	Resource: "colourwaves",
}

type Server struct {
	k8s         dynamic.Interface
	harborURL   string
	harborToken string
}

// ColourWaveView is what we send to the frontend — a flattened, JSON-friendly
// view of just the fields the UI cares about.
type ColourWaveView struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	State     string `json:"state"`
	Version   string `json:"version"`
	Colour    string `json:"colour"`
	Replicas  int64  `json:"replicas"`
}

// handleColourWaves lists all ColourWave CRs across all namespaces and returns
// them as JSON. The dynamic client returns unstructured objects, so we extract
// fields by navigating the map manually.
func (s *Server) handleColourWaves(w http.ResponseWriter, r *http.Request) {
	slog.Info("request", "method", r.Method, "path", r.URL.Path)

	list, err := s.k8s.Resource(colourWaveGVR).Namespace("").List(ctx(r), metav1.ListOptions{})
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to list colourwaves: %v", err), http.StatusInternalServerError)
		return
	}

	views := make([]ColourWaveView, 0, len(list.Items))
	for _, item := range list.Items {
		spec, _ := item.Object["spec"].(map[string]any)
		views = append(views, ColourWaveView{
			Name:      item.GetName(),
			Namespace: item.GetNamespace(),
			State:     stringField(spec, "state"),
			Version:   stringField(spec, "version"),
			Colour:    stringField(spec, "colour"),
			Replicas:  int64Field(spec, "replicas"),
		})
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(views); err != nil {
		slog.Error("failed to encode colourwaves response", "error", err)
	}
}

// PatchRequest is the body the frontend POSTs to change a ColourWave.
type PatchRequest struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	State     string `json:"state"`
	Version   string `json:"version"`
	Replicas  int64  `json:"replicas"`
	Colour    string `json:"colour"`
}

// handlePatch applies a merge patch to a ColourWave CR. We use strategic merge
// patch so we only send the fields we want to change — Kubernetes merges them
// with the existing spec rather than replacing it wholesale.
func (s *Server) handlePatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	slog.Info("request", "method", r.Method, "path", r.URL.Path)

	var req PatchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	patch := map[string]any{
		"spec": map[string]any{
			"state":    req.State,
			"version":  req.Version,
			"replicas": req.Replicas,
			"colour":   req.Colour,
		},
	}
	patchBytes, _ := json.Marshal(patch)

	_, err := s.k8s.Resource(colourWaveGVR).Namespace(req.Namespace).Patch(
		ctx(r), req.Name, types.MergePatchType, patchBytes, metav1.PatchOptions{},
	)
	if err != nil {
		slog.Error("patch failed", "error", err)
		http.Error(w, fmt.Sprintf("patch failed: %v", err), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func ctx(r *http.Request) context.Context {
	return r.Context()
}

func stringField(m map[string]any, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

func int64Field(m map[string]any, key string) int64 {
	switch v := m[key].(type) {
	case int64:
		return v
	case float64:
		return int64(v)
	}
	return 0
}
