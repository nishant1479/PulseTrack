package storage

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yourname/pulsetrack/services/worker/internal/config"
)

type DB struct {
	pool *pgxpool.Pool
}

func NewDB(cfg *config.Config) (*DB, error) {
	pool, err := pgxpool.New(context.Background(), cfg.DBURL)
	if err != nil {
		return nil, err
	}
	return &DB{pool: pool}, nil
}

func (d *DB) Close() {
	d.pool.Close()
}

func (d *DB) InsertEvent(ctx context.Context, event map[string]interface{}) error {
	// Extract known fields
	id := fmt.Sprint(event["id"])
	user := fmt.Sprint(event["user_id"])
	etype := fmt.Sprint(event["event_type"])
	payload, _ := json.Marshal(event)
	ts := fmt.Sprint(event["timestamp"])

	_, err := d.pool.Exec(ctx,
		`INSERT INTO events (id, user_id, event_type, payload, created_at)
		 VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (id) DO NOTHING`,
		id, user, etype, payload, ts,
	)
	return err
}
