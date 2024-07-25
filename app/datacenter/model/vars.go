package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var ErrNotFound = sqlx.ErrNotFound

const (
	MillisecondsPerSecond int64 = 1000
	MillisecondsPerMinute       = 60 * MillisecondsPerSecond
	MillisecondsPerHour         = 60 * MillisecondsPerMinute
	MillisecondsPerDay          = 24 * MillisecondsPerHour
)
