package authorizer

import "github.com/golang-jwt/jwt/v5"

type (
	Subject struct {
		PartnerID      string `json:"partner_id"`
		ResourceAccess struct {
			Casbin struct {
				Roles []string `json:"roles"`
			} `json:"casbin"`
		} `json:"resource_access"`
		jwt.RegisteredClaims
	}
)

func (s *Subject) HasRole(role string) bool {
	for _, r := range s.ResourceAccess.Casbin.Roles {
		if r == role {
			return true
		}
	}
	return false
}
