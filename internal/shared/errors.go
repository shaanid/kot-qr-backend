package shared

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

/**
 * ErrNotFound is returned by repositories when no row matches.
 */
var ErrNotFound = errors.New("not found")

/**
 * ServerError logs the real error and sends the client a generic one,
 * so database details are never leaked.
 */
func ServerError(c *gin.Context, err error) {
	log.Printf("%s %s: %v", c.Request.Method, c.Request.URL.Path, err)
	c.JSON(http.StatusInternalServerError, gin.H{"error": "something went wrong"})
}
