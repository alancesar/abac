package main

import (
	"abac/authorizer"
	"errors"
	"log"
	"net/http"

	"github.com/casbin/casbin/v2"
)

func main() {
	e, err := casbin.NewEnforcer("model.conf", "policy.csv")
	if err != nil {
		log.Fatalf("failed to load casbin properties: %v", err)
	}

	auth := authorizer.NewCasbin(e)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		err := auth.Validate(r)
		if err != nil {
			if errors.Is(err, authorizer.ErrForbidden) {
				http.Error(w, err.Error(), http.StatusForbidden)
				return
			}

			if errors.Is(err, authorizer.ErrUnauthorized) {
				http.Error(w, err.Error(), http.StatusUnauthorized)
				return
			}

			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		if r.Method == http.MethodPost {
			w.WriteHeader(http.StatusCreated)
		} else {
			w.WriteHeader(http.StatusOK)
		}
	})

	if err := http.ListenAndServe(":8081", nil); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
