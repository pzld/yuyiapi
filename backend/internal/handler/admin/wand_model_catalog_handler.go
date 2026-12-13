package admin

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

func (h *AccountHandler) GetWandModelCatalog(c *gin.Context) {
	h.serveWandModelCatalog(c, false)
}

func (h *AccountHandler) RefreshWandModelCatalog(c *gin.Context) {
	h.serveWandModelCatalog(c, true)
}

func (h *AccountHandler) serveWandModelCatalog(c *gin.Context, refresh bool) {
	c.Header("Cache-Control", "no-store")
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid account ID")
		return
	}

	ctx := c.Request.Context()
	var catalog *service.WandModelCatalog
	if refresh {
		catalog, err = h.accountTestService.RefreshWandModelCatalog(ctx, id)
	} else {
		catalog, err = h.accountTestService.GetWandModelCatalog(ctx, id)
	}
	if err == nil {
		response.Success(c, catalog)
		return
	}
	if errors.Is(err, service.ErrAccountNotFound) {
		response.NotFound(c, "Account not found")
		return
	}
	var syncErr *service.UpstreamModelSyncError
	if errors.As(err, &syncErr) {
		switch syncErr.Kind {
		case service.UpstreamModelSyncErrorConfiguration:
			response.BadRequest(c, syncErr.SafeMessage())
		case service.UpstreamModelSyncErrorUpstream:
			response.Error(c, http.StatusBadGateway, syncErr.SafeMessage())
		default:
			response.InternalError(c, syncErr.SafeMessage())
		}
		return
	}
	response.InternalError(c, "Failed to load WandAPI model catalog")
}
