package handlers

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

/**
 * serverError logs the real error and sends the client a generic one,
 * so database details are never leaked.
 */
func serverError(c *gin.Context, err error) {
	log.Printf("%s %s: %v", c.Request.Method, c.Request.URL.Path, err)
	c.JSON(http.StatusInternalServerError, gin.H{"error": "something went wrong"})
}
