package handler

import "net/http"

type Route struct {
	Method      string
	Route       string
	HandlerFunc http.HandlerFunc
	Protected   bool
}

type HandlerBase struct {
	BaseRoute string
	Protected bool
	Routes    []Route
}

func (h *HandlerBase) BuildRoute(path string) string {
	return h.BaseRoute + path
}
