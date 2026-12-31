package core_transport_http_server

import (
	"fmt"
	"net/http"
)

type APIVersion string

var (
	APIVersion1 = APIVersion("v1")
	APIVersion2 = APIVersion("v2")
	APIVersion3 = APIVersion("v3")
)

type APIVersionRouter struct {
	apiVersion APIVersion
	mux        *http.ServeMux
}

func NewAPIVersionRouter(apiVersion APIVersion) *APIVersionRouter {
	return &APIVersionRouter{
		apiVersion: apiVersion,
		mux:        http.NewServeMux(),
	}
}

func (r *APIVersionRouter) RegisterRotes(routes ...Route) {
	for _, route := range routes {
		pattern := fmt.Sprintf("%s %s", route.Method, route.Path)

		r.mux.Handle(
			pattern,
			route.Handler,
		)
	}
}
