package handlers

import (
	"net"
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"
)

// RequireDirectHost only serves requests addressed to localhost or a bare IP.
// A hostile website can point its own DNS name at this server, which makes its
// requests look same-origin and skips the CORS check; it can't do that with an IP.
func RequireDirectHost(c *gin.Context) {
	u, err := url.Parse("http://" + c.Request.Host)
	if err != nil || (u.Hostname() != "localhost" && net.ParseIP(u.Hostname()) == nil) {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}
	c.Next()
}
