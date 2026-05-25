package service

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"forest-core/internal/model"
	"forest-core/internal/repository"
)

type TreeRecordService struct {
	repo *repository.TreeRecordRepository
}

func NewTreeRecordService(repo *repository.TreeRecordRepository) *TreeRecordService {
	return &TreeRecordService{repo: repo}
}

func (s *TreeRecordService) CreateTreeRecord(imageURL string, req *model.TreeRecordRequest) (*model.TreeRecord, error) {
	record := &model.TreeRecord{
		ImageURL:    imageURL,
		Latitude:    req.Latitude,
		Longitude:   req.Longitude,
		DiseaseType: req.DiseaseType,
		Severity:    req.Severity,
		Status:      "pending",
		DroneID:     req.DroneID,
	}

	if record.DiseaseType == "" {
		record.DiseaseType = "other"
	}
	if record.Severity == 0 {
		record.Severity = 1
	}

	err := s.repo.Create(record)
	if err != nil {
		return nil, err
	}

	GetHub().Broadcast("new_tree", record)

	return record, nil
}

func (s *TreeRecordService) GetTreeRecord(id string) (*model.TreeRecord, error) {
	return s.repo.FindByID(id)
}

func (s *TreeRecordService) GetTreeRecords(page, pageSize int, diseaseType, status string) ([]model.TreeRecord, int64, error) {
	return s.repo.FindAll(page, pageSize, diseaseType, status)
}

func (s *TreeRecordService) GetAllTreeRecords() ([]model.TreeRecord, error) {
	return s.repo.FindAllNoLimit()
}

func (s *TreeRecordService) UpdateTreeRecord(id string, req *model.TreeRecordUpdateRequest) (*model.TreeRecord, error) {
	record, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if req.DiseaseType != "" {
		record.DiseaseType = req.DiseaseType
	}
	if req.Severity != 0 {
		record.Severity = req.Severity
	}
	if req.Status != "" {
		record.Status = req.Status
	}

	err = s.repo.Update(record)
	if err != nil {
		return nil, err
	}

	GetHub().Broadcast("update_tree", record)

	return record, nil
}

func (s *TreeRecordService) DeleteTreeRecord(id string) error {
	record, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	if record.ImageURL != "" {
		imagePath := filepath.Join("uploads", record.ImageURL)
		os.Remove(imagePath)
	}

	err = s.repo.Delete(id)
	if err != nil {
		return err
	}

	GetHub().Broadcast("delete_tree", map[string]string{"id": id})

	return nil
}

func (s *TreeRecordService) GetStatsOverview() (*model.StatsOverview, error) {
	return s.repo.GetStatsOverview()
}

func (s *TreeRecordService) GetTrendData(days int) ([]model.TrendPoint, error) {
	if days <= 0 {
		days = 30
	}
	return s.repo.GetTrendData(days)
}

func (s *TreeRecordService) SaveImage(filename string, data []byte) (string, error) {
	dateDir := time.Now().Format("20060102")
	dir := filepath.Join("uploads", dateDir)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}

	fullPath := filepath.Join(dir, filename)
	if err := os.WriteFile(fullPath, data, 0644); err != nil {
		return "", err
	}

	return fmt.Sprintf("%s/%s", dateDir, filename), nil
}

func (s *TreeRecordService) SaveImageFromFile(filename string, src io.Reader, size int64) (string, error) {
	dateDir := time.Now().Format("20060102")
	dir := filepath.Join("uploads", dateDir)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}

	fullPath := filepath.Join(dir, filename)
	dst, err := os.Create(fullPath)
	if err != nil {
		return "", err
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		return "", err
	}

	return fmt.Sprintf("%s/%s", dateDir, filename), nil
}
