package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNodeHandler(t *testing.T) {
	old := nodes
	defer func() { nodes = old }()
	nodes = map[string]Node{"model": {ID: "model", Kind: "model"}}
	for _, tc := range []struct {
		method, path string
		status       int
	}{
		{"GET", "/nodes/model", http.StatusOK},
		{"GET", "/nodes/missing", http.StatusNotFound},
		{"GET", "/nodes/model/extra", http.StatusNotFound},
		{"POST", "/nodes/model", http.StatusMethodNotAllowed},
	} {
		w := httptest.NewRecorder()
		nodeHandler(w, httptest.NewRequest(tc.method, tc.path, nil))
		if w.Code != tc.status {
			t.Errorf("%s %s: got %d", tc.method, tc.path, w.Code)
		}
		if tc.status == http.StatusOK {
			var n Node
			if err := json.Unmarshal(w.Body.Bytes(), &n); err != nil || n.ID != "model" {
				t.Errorf("invalid response: %s", w.Body.String())
			}
		}
	}
}
