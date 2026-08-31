package aghhttp

import (
	"net/http"
)

// Registrar registers an HTTP handler for a method and path.
//
// TODO(s.chzhen):  Implement [httputil.Router].
type Registrar interface {
	Register(method, path string, h http.HandlerFunc)
}

// EmptyRegistrar is an implementation of [Registrar] that does nothing.
type EmptyRegistrar struct{}

// type check
var _ Registrar = EmptyRegistrar{}

// Register implements the [Registrar] interface.
func (EmptyRegistrar) Register(_, _ string, _ http.HandlerFunc) {}

// WrapFunc is a wrapper function that builds an HTTP handler for a route.
type WrapFunc func(method string, h http.HandlerFunc) (wrapped http.Handler)

// DefaultRegistrar is an implementation of [Registrar] that registers handlers
// after applying a user-provided wrapper function.
type DefaultRegistrar struct {
	mux    *http.ServeMux
	wrapFn WrapFunc
}

// NewDefaultRegistrar returns a new properly initialized *DefaultRegistrar.
// mux and wrap must not be nil.
func NewDefaultRegistrar(mux *http.ServeMux, wrap WrapFunc) (r *DefaultRegistrar) {
	return &DefaultRegistrar{
		mux:    mux,
		wrapFn: wrap,
	}
}

// type check
var _ Registrar = (*DefaultRegistrar)(nil)

// Register implements the [Registrar] interface.
//
// The method is included in the ServeMux pattern (Go 1.22+ syntax,
// "METHOD /path") so that routes sharing a path but differing in method do
// not conflict.  The wrapFn's own method check remains as a redundant guard.
func (r *DefaultRegistrar) Register(method, path string, h http.HandlerFunc) {
	wrapped := r.wrapFn(method, h)
	r.mux.Handle(method+" "+path, wrapped)
}
