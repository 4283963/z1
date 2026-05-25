package service

import (
	"fmt"
	"time"

	"forest-core/internal/model"
	"forest-core/internal/repository"

	"github.com/google/uuid"
)

type DispatchService struct {
	rangerRepo *repository.RangerRepository
	orderRepo  *repository.DispatchOrderRepository
	treeRepo   *repository.TreeRecordRepository
	smsService *SMSService
}

func NewDispatchService(
	rangerRepo *repository.RangerRepository,
	orderRepo *repository.DispatchOrderRepository,
	treeRepo *repository.TreeRecordRepository,
	smsService *SMSService,
) *DispatchService {
	return &DispatchService{
		rangerRepo: rangerRepo,
		orderRepo:  orderRepo,
		treeRepo:   treeRepo,
		smsService: smsService,
	}
}

func (s *DispatchService) DispatchToRanger(treeID, rangerID, message string) (*model.DispatchResponse, error) {
	tree, err := s.treeRepo.FindByID(treeID)
	if err != nil {
		return &model.DispatchResponse{
			Success: false,
			Message: "病树记录不存在",
		}, err
	}

	if tree.Status == "processing" {
		return &model.DispatchResponse{
			Success: false,
			Message: "该任务已在处理中",
		}, nil
	}

	var ranger *model.Ranger
	var distance float64

	if rangerID != "" {
		ranger, err = s.rangerRepo.FindByID(rangerID)
		if err != nil {
			return &model.DispatchResponse{
				Success: false,
				Message: "指定的护林员不存在",
			}, err
		}
		if ranger.Status != "active" {
			return &model.DispatchResponse{
				Success: false,
				Message: "该护林员当前不在线",
			}, nil
		}
	} else {
		ranger, distance, err = s.rangerRepo.FindNearestRanger(tree.Latitude, tree.Longitude)
		if err != nil {
			return &model.DispatchResponse{
				Success: false,
				Message: "查找最近护林员失败",
			}, err
		}
		if ranger == nil {
			return &model.DispatchResponse{
				Success: false,
				Message: "没有可用的护林员",
			}, nil
		}
	}

	now := time.Now()
	rangerUUID := ranger.ID
	tree.Status = "processing"
	tree.RangerID = &rangerUUID
	tree.DispatchedAt = &now
	tree.UpdatedAt = now

	if err := s.treeRepo.Update(tree); err != nil {
		return &model.DispatchResponse{
			Success: false,
			Message: "更新病树状态失败",
		}, err
	}

	order := &model.DispatchOrder{
		ID:           uuid.New(),
		TreeID:       tree.ID,
		RangerID:     ranger.ID,
		Status:       "dispatched",
		Message:      message,
		DispatchedAt: now,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.orderRepo.Create(order); err != nil {
		return &model.DispatchResponse{
			Success: false,
			Message: "创建派单记录失败",
		}, err
	}

	diseaseLabel := getDiseaseLabel(tree.DiseaseType)
	severityLabel := getSeverityLabel(tree.Severity)
	location := fmt.Sprintf("%.4f°N, %.4f°E", tree.Latitude, tree.Longitude)

	if err := s.smsService.SendDispatchNotification(
		ranger.Name,
		ranger.Phone,
		diseaseLabel,
		severityLabel,
		location,
	); err != nil {
		log.Printf("发送短信失败，但派单已创建: %v", err)
	}

	GetHub().Broadcast("update_tree", tree)
	GetHub().Broadcast("new_dispatch", map[string]interface{}{
		"order_id":  order.ID.String(),
		"tree_id":   tree.ID.String(),
		"ranger":    ranger.Name,
		"phone":     ranger.Phone,
		"distance":  distance,
		"status":    "dispatched",
	})

	return &model.DispatchResponse{
		Success:     true,
		Message:     fmt.Sprintf("已派单给%s（%s）", ranger.Name, ranger.Phone),
		OrderID:     order.ID.String(),
		RangerName:  ranger.Name,
		RangerPhone: ranger.Phone,
	}, nil
}

func (s *DispatchService) GetRangersNearby(lat, lng float64) ([]model.RangerResponse, error) {
	allRangers, err := s.rangerRepo.FindAllActive()
	if err != nil {
		return nil, err
	}

	var result []model.RangerResponse
	for _, r := range allRangers {
		dist := calculateDistance(lat, lng, r.AreaCenterLat, r.AreaCenterLng)
		if dist <= r.AreaRadius*2 {
			result = append(result, model.RangerResponse{
				ID:       r.ID.String(),
				Name:     r.Name,
				Phone:    r.Phone,
				Area:     r.Area,
				Status:   r.Status,
				Distance: dist,
			})
		}
	}

	if len(result) == 0 {
		for _, r := range allRangers {
			dist := calculateDistance(lat, lng, r.AreaCenterLat, r.AreaCenterLng)
			result = append(result, model.RangerResponse{
				ID:       r.ID.String(),
				Name:     r.Name,
				Phone:    r.Phone,
				Area:     r.Area,
				Status:   r.Status,
				Distance: dist,
			})
		}
	}

	return result, nil
}

func (s *DispatchService) GetAllRangers() ([]model.RangerResponse, error) {
	allRangers, err := s.rangerRepo.FindAllActive()
	if err != nil {
		return nil, err
	}

	var result []model.RangerResponse
	for _, r := range allRangers {
		result = append(result, model.RangerResponse{
			ID:     r.ID.String(),
			Name:   r.Name,
			Phone:  r.Phone,
			Area:   r.Area,
			Status: r.Status,
		})
	}

	return result, nil
}

func getDiseaseLabel(diseaseType string) string {
	labels := map[string]string{
		"pine_wood_nematode": "松材线虫病",
		"pine_bark_beetle":   "松树小蠹虫",
		"pine_wilt":          "松树枯萎病",
		"other":              "其他病害",
	}
	if label, ok := labels[diseaseType]; ok {
		return label
	}
	return diseaseType
}

func getSeverityLabel(severity int) string {
	labels := map[int]string{
		1: "轻微",
		2: "轻度",
		3: "中度",
		4: "重度",
		5: "严重",
	}
	if label, ok := labels[severity]; ok {
		return label
	}
	return fmt.Sprintf("%d级", severity)
}
