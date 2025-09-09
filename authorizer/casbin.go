package authorizer

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/casbin/casbin/v2"
	"github.com/golang-jwt/jwt/v5"
)

type (
	Casbin struct {
		enforcer *casbin.Enforcer
	}
)

func NewCasbin(enforcer *casbin.Enforcer) *Casbin {
	return &Casbin{
		enforcer: enforcer,
	}
}

func (c Casbin) Validate(r *http.Request) error {
	rawToken := r.Header.Get("Authorization")
	rawToken = strings.TrimPrefix(rawToken, "Bearer ")

	sub := &Subject{}
	_, _, err := jwt.NewParser().ParseUnverified(rawToken, sub)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUnauthorized, err)
	}

	env := &Environment{ReferenceDate: time.Now()}
	if ok, err := c.enforcer.Enforce(sub, mapPathToObject(r.URL.Path), mapMethodToAction(r.Method), env); !ok || err != nil {
		return fmt.Errorf("%w: access not allowed", ErrForbidden)
	}

	return nil
}
