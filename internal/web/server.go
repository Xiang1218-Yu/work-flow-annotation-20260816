package web

import (
	_ "embed"
	"encoding/json"
	"net/http"

	"github.com/Xiang1218-Yu/work-flow/internal/domain"
	"github.com/Xiang1218-Yu/work-flow/internal/render"
	"github.com/Xiang1218-Yu/work-flow/internal/service"
)

//go:embed static/index.html
var indexHTML []byte

type Server struct {
	mux *http.ServeMux
}

func New() *Server {
	s := &Server{mux: http.NewServeMux()}
	s.mux.HandleFunc("/", s.handleIndex)
	s.mux.HandleFunc("/api/render", s.handleRender)
	return s
}

func (s *Server) ListenAndServe(addr string) error {
	return http.ListenAndServe(addr, s.mux)
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(indexHTML)
}

type renderRequest struct {
	Name  string        `json:"Name"`
	Nodes []domain.Node `json:"Nodes"`
	Edges []domain.Edge `json:"Edges"`
}

type renderResponse struct {
	Mermaid string `json:"mermaid"`
	Title   string `json:"title"`
	Nodes   int    `json:"nodes"`
	Edges   int    `json:"edges"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func (s *Server) handleRender(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		writeJSON(w, http.StatusMethodNotAllowed, errorResponse{Error: "method not allowed"})
		return
	}

	var req renderRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid json: " + err.Error()})
		return
	}

	workflow := domain.Workflow{Name: req.Name, Nodes: req.Nodes, Edges: req.Edges}
	diagram, err := service.Compile(workflow)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, renderResponse{
		Mermaid: render.Mermaid(diagram),
		Title:   diagram.Title(),
		Nodes:   diagram.NodeCount(),
		Edges:   diagram.EdgeCount(),
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
