package handler

import (
	"net/http"
	"strconv"

	"forest-core/internal/model"
	"forest-core/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type TreeRecordHandler struct {
	service *service.TreeRecordService
}

func NewTreeRecordHandler(service *service.TreeRecordService) *TreeRecordHandler {
	return &TreeRecordHandler{service: service}
}

func (h *TreeRecordHandler) GetTreeRecords(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	diseaseType := c.Query("disease_type")
	status := c.Query("status")

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	records, total, err := h.service.GetTreeRecords(page, pageSize, diseaseType, status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, model.PaginatedResponse{
		Data:     records,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}

func (h *TreeRecordHandler) GetTreeRecord(c *gin.Context) {
	id := c.Param("id")

	record, err := h.service.GetTreeRecord(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "记录不存在"})
		return
	}

	c.JSON(http.StatusOK, record)
}

func (h *TreeRecordHandler) CreateTreeRecord(c *gin.Context) {
	var req model.TreeRecordRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	file, err := c.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请上传图片文件"})
		return
	}

	filename := uuid.New().String()[:8] + "_" + file.Filename

	src, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取图片失败"})
		return
	}
	defer src.Close()

	imagePath, err := h.service.SaveImageFromFile(filename, src, file.Size)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "保存图片失败"})
		return
	}

	record, err := h.service.CreateTreeRecord(imagePath, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, record)
}

func (h *TreeRecordHandler) UpdateTreeRecord(c *gin.Context) {
	id := c.Param("id")

	var req model.TreeRecordUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	record, err := h.service.UpdateTreeRecord(id, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, record)
}

func (h *TreeRecordHandler) DeleteTreeRecord(c *gin.Context) {
	id := c.Param("id")

	if err := h.service.DeleteTreeRecord(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

func (h *TreeRecordHandler) GetAllTreeRecords(c *gin.Context) {
	records, err := h.service.GetAllTreeRecords()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, records)
}

func (h *TreeRecordHandler) UploadFromDrone(c *gin.Context) {
	var req model.TreeRecordRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	file, err := c.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "请上传图片文件"})
		return
	}

	filename := uuid.New().String()[:8] + "_" + file.Filename

	src, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "读取图片失败"})
		return
	}
	defer src.Close()

	imagePath, err := h.service.SaveImageFromFile(filename, src, file.Size)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "保存图片失败"})
		return
	}

	record, err := h.service.CreateTreeRecord(imagePath, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "数据接收成功",
		"tree_id": record.ID.String(),
	})
}

func (h *TreeRecordHandler) GetStatsOverview(c *gin.Context) {
	stats, err := h.service.GetStatsOverview()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, stats)
}

func (h *TreeRecordHandler) GetTrendData(c *gin.Context) {
	days, _ := strconv.Atoi(c.DefaultQuery("days", "30"))

	trend, err := h.service.GetTrendData(days)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, trend)
}
