package handler

import (
	"gin-secure-api/pkg/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Handle_Panic(c *gin.Context) {
	panic("test panic for recovery middleware")
}

func Handle_Error(c *gin.Context) {
	utils.Error(c, http.StatusBadRequest, "this is a test error")
}
