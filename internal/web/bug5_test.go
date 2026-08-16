package web

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRenderResponseReportsEdgeCount(t *testing.T) {
	req := httptest.NewRequest("POST", "/api/render", strings.NewReader(`{"Name":"x","Nodes":[{"ID":"a","Label":"A"},{"ID":"b","Label":"B"}],"Edges":[{"From":"a","To":"b"}]}`))
	rec := httptest.NewRecorder()
	New().mux.ServeHTTP(rec, req)
	var body struct {
		Edges int `json:"edges"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Edges != 1 {
		t.Fatalf("edges=%d, want 1", body.Edges)
	}
}
