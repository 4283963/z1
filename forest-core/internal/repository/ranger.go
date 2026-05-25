package repository

import (
	"math"

	"forest-core/internal/model"

	"gorm.io/gorm"
)

type RangerRepository struct {
	db *gorm.DB
}

func NewRangerRepository(db *gorm.DB) *RangerRepository {
	return &RangerRepository{db: db}
}

func (r *RangerRepository) FindByID(id string) (*model.Ranger, error) {
	var ranger model.Ranger
	err := r.db.Where("id = ?", id).First(&ranger).Error
	if err != nil {
		return nil, err
	}
	return &ranger, nil
}

func (r *RangerRepository) FindAllActive() ([]model.Ranger, error) {
	var rangers []model.Ranger
	err := r.db.Where("status = ?", "active").Find(&rangers).Error
	return rangers, err
}

func (r *RangerRepository) FindNearestRanger(lat, lng float64) (*model.Ranger, float64, error) {
	var rangers []model.Ranger
	err := r.db.Where("status = ?", "active").Find(&rangers).Error
	if err != nil {
		return nil, 0, err
	}

	if len(rangers) == 0 {
		return nil, 0, nil
	}

	var nearest *model.Ranger
	minDist := math.MaxFloat64

	for i := range rangers {
		dist := calculateDistance(lat, lng, rangers[i].AreaCenterLat, rangers[i].AreaCenterLng)
		if dist < minDist && dist <= rangers[i].AreaRadius {
			minDist = dist
			nearest = &rangers[i]
		}
	}

	if nearest == nil && len(rangers) > 0 {
		nearest = &rangers[0]
		minDist = calculateDistance(lat, lng, nearest.AreaCenterLat, nearest.AreaCenterLng)
	}

	return nearest, minDist, nil
}

func calculateDistance(lat1, lng1, lat2, lng2 float64) float64 {
	const R = 6371000

	phi1 := lat1 * math.Pi / 180
	phi2 := lat2 * math.Pi / 180
	dPhi := (lat2 - lat1) * math.Pi / 180
	dLambda := (lng2 - lng1) * math.Pi / 180

	a := math.Sin(dPhi/2)*math.Sin(dPhi/2) +
		math.Cos(phi1)*math.Cos(phi2)*
			math.Sin(dLambda/2)*math.Sin(dLambda/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return R * c
}

type DispatchOrderRepository struct {
	db *gorm.DB
}

func NewDispatchOrderRepository(db *gorm.DB) *DispatchOrderRepository {
	return &DispatchOrderRepository{db: db}
}

func (r *DispatchOrderRepository) Create(order *model.DispatchOrder) error {
	return r.db.Create(order).Error
}

func (r *DispatchOrderRepository) FindByTreeID(treeID string) (*model.DispatchOrder, error) {
	var order model.DispatchOrder
	err := r.db.Where("tree_id = ?", treeID).Order("created_at DESC").First(&order).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

func (r *DispatchOrderRepository) Update(order *model.DispatchOrder) error {
	return r.db.Save(order).Error
}
