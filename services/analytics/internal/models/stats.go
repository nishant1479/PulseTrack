package models

type StatsResponse struct {
	TotalEvents int64 `json:"total_events"`
	ActiveUsers int64 `json:"active_users"`
}
