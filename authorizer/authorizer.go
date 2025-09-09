package authorizer

import (
	"errors"
	"net/http"
	"strings"
)

var (
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden    = errors.New("forbidden")
)

func mapPathToObject(path string) string {
	switch {
	case strings.HasPrefix(path, "/quotes"):
		return "quotes"
	case strings.HasPrefix(path, "/exchange"):
		return "exchange"
	default:
		return "unknown"
	}
}

func mapMethodToAction(method string) string {
	switch method {
	case http.MethodGet:
		return "read"
	case http.MethodPost:
		return "write"
	case http.MethodPut:
		return "update"
	case http.MethodDelete:
		return "delete"
	default:
		return "unknown"
	}
}
