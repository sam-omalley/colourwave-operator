package main

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"sort"
)

type harborArtifact struct {
	Tags []struct {
		Name string `json:"name"`
	} `json:"tags"`
}

// handleTags proxies a request to Harbor's artifact API and returns a sorted
// list of tags for the colourwave/app repository. The frontend uses this to
// populate the version dropdown.
func (s *Server) handleTags(w http.ResponseWriter, r *http.Request) {
	url := fmt.Sprintf("%s/api/v2.0/projects/colourwave/repositories/app/artifacts?with_tag=true&page_size=50",
		s.harborURL)

	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, url, nil)
	if err != nil {
		http.Error(w, "failed to build harbor request", http.StatusInternalServerError)
		return
	}
	if s.harborToken != "" {
		req.Header.Set("Authorization", "Basic "+s.harborToken)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		http.Error(w, fmt.Sprintf("harbor request failed: %v", err), http.StatusBadGateway)
		return
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			slog.Warn("failed to close harbor response body", "error", err)
		}
	}()

	var artifacts []harborArtifact
	if err := json.NewDecoder(resp.Body).Decode(&artifacts); err != nil {
		http.Error(w, "failed to decode harbor response", http.StatusInternalServerError)
		return
	}

	var tags []string
	for _, a := range artifacts {
		for _, t := range a.Tags {
			tags = append(tags, t.Name)
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(tags)))

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(tags); err != nil {
		slog.Error("failed to encode tags response", "error", err)
	}
}
