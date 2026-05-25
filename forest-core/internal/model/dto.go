package model

type TreeRecordRequest struct {
	DroneID     string  `form:"drone_id" binding:"required"`
	Latitude    float64 `form:"latitude" binding:"required,gte=-90,lte=90"`
	Longitude   float64 `form:"longitude" binding:"required,gte=-180,lte=180"`
	DiseaseType string  `form:"disease_type"`
	Severity    int     `form:"severity" binding:"gte=1,lte=5"`
	MissionID   string  `form:"mission_id"`
}

type TreeRecordUpdateRequest struct {
	DiseaseType string `json:"disease_type"`
	Severity    int    `json:"severity" binding:"gte=1,lte=5"`
	Status      string `json:"status"`
}

type TreeRecordResponse struct {
	ID          string  `json:"id"`
	ImageURL    string  `json:"image_url"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	DiseaseType string  `json:"disease_type"`
	Severity    int     `json:"severity"`
	Status      string  `json:"status"`
	DroneID     string  `json:"drone_id"`
	CreatedAt   string  `json:"created_at"`
}

type PaginatedResponse struct {
	Data     interface{} `json:"data"`
	Total    int64       `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
}

type StatsOverview struct {
	TotalTrees  int64            `json:"total_trees"`
	TodayNew    int64            `json:"today_new"`
	BySeverity  map[string]int64 `json:"by_severity"`
	ByDisease   map[string]int64 `json:"by_disease"`
}

type TrendPoint struct {
	Date  string `json:"date"`
	Count int64  `json:"count"`
}

type WebSocketMessage struct {
	Type      string      `json:"type"`
	Data      interface{} `json:"data"`
	Timestamp string      `json:"timestamp"`
}

type DispatchRequest struct {
	TreeID   string `json:"tree_id" binding:"required"`
	RangerID string `json:"ranger_id"`
	Message  string `json:"message"`
}

type DispatchResponse struct {
	Success    bool   `json:"success"`
	Message    string `json:"message"`
	OrderID    string `json:"order_id,omitempty"`
	RangerName string `json:"ranger_name,omitempty"`
	RangerPhone string `json:"ranger_phone,omitempty"`
}

type RangerResponse struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Phone    string  `json:"phone"`
	Area     string  `json:"area"`
	Status   string  `json:"status"`
	Distance float64 `json:"distance,omitempty"`
}
