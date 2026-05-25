package repository

import (
	"time"

	"forest-core/internal/model"

	"gorm.io/gorm"
)

type TreeRecordRepository struct {
	db *gorm.DB
}

func NewTreeRecordRepository(db *gorm.DB) *TreeRecordRepository {
	return &TreeRecordRepository{db: db}
}

func (r *TreeRecordRepository) Create(record *model.TreeRecord) error {
	return r.db.Create(record).Error
}

func (r *TreeRecordRepository) FindByID(id string) (*model.TreeRecord, error) {
	var record model.TreeRecord
	err := r.db.Where("id = ?", id).First(&record).Error
	if err != nil {
		return nil, err
	}
	return &record, nil
}

func (r *TreeRecordRepository) FindAll(page, pageSize int, diseaseType, status string) ([]model.TreeRecord, int64, error) {
	var records []model.TreeRecord
	var total int64

	query := r.db.Model(&model.TreeRecord{})

	if diseaseType != "" {
		query = query.Where("disease_type = ?", diseaseType)
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}

	query.Count(&total)

	offset := (page - 1) * pageSize
	err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&records).Error
	if err != nil {
		return nil, 0, err
	}

	return records, total, nil
}

func (r *TreeRecordRepository) Update(record *model.TreeRecord) error {
	return r.db.Save(record).Error
}

func (r *TreeRecordRepository) Delete(id string) error {
	return r.db.Where("id = ?", id).Delete(&model.TreeRecord{}).Error
}

func (r *TreeRecordRepository) FindAllNoLimit() ([]model.TreeRecord, error) {
	var records []model.TreeRecord
	err := r.db.Order("created_at DESC").Find(&records).Error
	return records, err
}

func (r *TreeRecordRepository) GetStatsOverview() (*model.StatsOverview, error) {
	var stats model.StatsOverview
	stats.BySeverity = make(map[string]int64)
	stats.ByDisease = make(map[string]int64)

	r.db.Model(&model.TreeRecord{}).Count(&stats.TotalTrees)

	today := time.Now().Format("2006-01-02")
	r.db.Model(&model.TreeRecord{}).Where("DATE(created_at) = ?", today).Count(&stats.TodayNew)

	type countResult struct {
		Key   string
		Count int64
	}

	var severityResults []countResult
	r.db.Model(&model.TreeRecord{}).
		Select("severity as key, count(*) as count").
		Group("severity").
		Scan(&severityResults)
	for _, r := range severityResults {
		stats.BySeverity[r.Key] = r.Count
	}

	var diseaseResults []countResult
	r.db.Model(&model.TreeRecord{}).
		Select("disease_type as key, count(*) as count").
		Group("disease_type").
		Scan(&diseaseResults)
	for _, r := range diseaseResults {
		stats.ByDisease[r.Key] = r.Count
	}

	return &stats, nil
}

func (r *TreeRecordRepository) GetTrendData(days int) ([]model.TrendPoint, error) {
	var results []model.TrendPoint

	startDate := time.Now().AddDate(0, 0, -days)

	r.db.Model(&model.TreeRecord{}).
		Select("DATE(created_at) as date, COUNT(*) as count").
		Where("created_at >= ?", startDate).
		Group("DATE(created_at)").
		Order("date ASC").
		Scan(&results)

	return results, nil
}
