package query

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

)

type QueryService struct {
	db    *sql.DB
	cache *cache.Cache
}

func NewQueryService(db *sql.DB, cache *cache.Cache) *QueryService {
	return &QueryService{db: db, cache: cache}
}

// GetStats returns total events + active users in last 24h
func (q *QueryService) GetStats(ctx context.Context) (*models.StatsResponse, error) {
	// Check cache first
	if cached, err := q.cache.Get(ctx, "stats"); err == nil {
		var res models.StatsResponse
		if err := json.Unmarshal([]byte(cached), &res); err == nil {
			return &res, nil
		}
	}

	// Query DB
	row := q.db.QueryRowContext(ctx, `
		SELECT COUNT(*) AS total,
		       COUNT(DISTINCT user_id) AS active_users
		FROM events
		WHERE timestamp > now() - interval '24 hours'
	`)

	var res models.StatsResponse
	if err := row.Scan(&res.TotalEvents, &res.ActiveUsers); err != nil {
		return nil, err
	}

	// Cache for 30s
	data, _ := json.Marshal(res)
	q.cache.Set(ctx, "stats", string(data), 30*time.Second)

	return &res, nil
}
