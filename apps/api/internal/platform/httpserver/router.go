package httpserver

import "net/http"

// Router is the subset of http.ServeMux used by slice Routes helpers.
// Tests may substitute a RecordingMux to capture registered patterns.
type Router interface {
	Handle(pattern string, handler http.Handler)
	HandleFunc(pattern string, handler func(http.ResponseWriter, *http.Request))
}

// RecordingMux wraps ServeMux and records every registered pattern.
type RecordingMux struct {
	*http.ServeMux
	Patterns []string
}

func NewRecordingMux() *RecordingMux {
	return &RecordingMux{ServeMux: http.NewServeMux()}
}

func (m *RecordingMux) Handle(pattern string, handler http.Handler) {
	m.Patterns = append(m.Patterns, pattern)
	m.ServeMux.Handle(pattern, handler)
}

func (m *RecordingMux) HandleFunc(pattern string, handler func(http.ResponseWriter, *http.Request)) {
	m.Patterns = append(m.Patterns, pattern)
	m.ServeMux.HandleFunc(pattern, handler)
}
