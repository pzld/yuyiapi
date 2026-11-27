package admin

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestSystemHandlerReturnsRunningVersion(t *testing.T) {
	router := gin.New()
	handler := NewSystemHandler(service.BuildInfo{Version: "1.2.3"}, nil)
	router.GET("/api/v1/admin/system/version", handler.GetVersion)
	res := httptest.NewRecorder()
	router.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/admin/system/version", nil))
	require.Equal(t, http.StatusOK, res.Code)
	require.JSONEq(t, `{"code":0,"message":"success","data":{"version":"1.2.3"}}`, res.Body.String())
}
