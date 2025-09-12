package utils

import (
	"github.com/google/uuid"
	"time"
)

func NewUUID() string {
	return uuid.New().String()
}

func NowUTC() time.Time {
	return time.Now().UTC()
}
