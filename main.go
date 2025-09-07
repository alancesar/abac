package main

import (
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/casbin/casbin/v2"
	"github.com/golang-jwt/jwt/v5"
)

type Subject struct {
	PartnerID      string `json:"partner_id"`
	ResourceAccess struct {
		Casbin struct {
			Roles []string `json:"roles"`
		} `json:"casbin"`
	} `json:"resource_access"`
	jwt.RegisteredClaims
}

func (s *Subject) HasRole(role string) bool {
	for _, r := range s.ResourceAccess.Casbin.Roles {
		if r == role {
			return true
		}
	}
	return false
}

func (s *Subject) IsWindowOpen() bool {
	now := time.Now()
	if now.Weekday() == time.Saturday || now.Weekday() == time.Sunday {
		return false
	}

	if now.Hour() >= 9 && now.Hour() < 18 {
		return true
	}

	return false
}

func main() {
	e, err := casbin.NewEnforcer("model.conf", "policy.csv")
	if err != nil {
		log.Fatalf("failed to load casbin properties: %v", err)
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		rawToken := r.Header.Get("Authorization")
		rawToken = strings.TrimPrefix(rawToken, "Bearer ")

		sub := &Subject{}
		_, _, err := jwt.NewParser().ParseUnverified(rawToken, sub)
		if err != nil {
			http.Error(w, "invalid token", http.StatusUnauthorized)
			return
		}

		if ok, err := e.Enforce(sub, r.URL.Path, r.Method); !ok || err != nil {
			http.Error(w, "access not allowed", http.StatusForbidden)
			return
		}
	})

	if err := http.ListenAndServe(":8081", nil); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
