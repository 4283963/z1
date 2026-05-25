package handler

import (
	"net/http"
	"strconv"

	"forest-core/internal/model"
	"forest-core/internal/service"

	"github.com/gin-gonic/gin"
)

type DispatchHandler struct {
	dispatchService *service.DispatchService
}

func NewDispatchHandler(dispatchService *service.DispatchService) *DispatchHandler {
	return &DispatchHandler{dispatchService: dispatchService}
}

func (h *DispatchHandler) DispatchToRanger(c *gin.Context) {
	var req model.DispatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.DispatchResponse{
			Success: false,
			Message: "请求参数错误",
		})
		return
	}

	if req.TreeID == "" {
		c.JSON(http.StatusBadRequest, model.DispatchResponse{
			Success: false,
			Message: "请指定病树ID",
		})
		return
	}

	result, err := h.dispatchService.DispatchToRanger(req.TreeID, req.RangerID, req.Message)
	if err != nil {
		c.JSON(http.StatusInternalServerError, result)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *DispatchHandler) GetRangersNearby(c *gin.Context) {
	latStr := c.Query("lat")
	lngStr := c.Query("lng")

	lat, err := strconv.ParseFloat(latStr, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的纬度"})
		return
	}

	lng, err := strconv.ParseFloat(lngStr, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的经度"})
		return
	}

	rangers, err := h.dispatchService.GetRangersNearby(lat, lng)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, rangers)
}

func (h *DispatchHandler) GetAllRangers(c *gin.Context) {
	rangers, err := h.dispatchService.GetAllRangers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, rangers)
}
