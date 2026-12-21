package apiUtils

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

func ParseID(c *gin.Context) (string, error) {
	return ParseParam(c, "id")
}

func ParseParam(c *gin.Context, name string) (string, error) {
	param := c.Param(name)

	if param == "" {
		return "", fmt.Errorf("path parameter %q is missing", name)
	}

	return param, nil
}
