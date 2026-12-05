package httpapi

import "github.com/gin-gonic/gin"

type contextKey string

const userKey contextKey = "courverse.user"

type Principal struct{ UserID, SessionID string }

func PrincipalFrom(c *gin.Context) (Principal, bool) {
	v, ok := c.Get(string(userKey))
	if !ok {
		return Principal{}, false
	}
	p, ok := v.(Principal)
	return p, ok
}
