package model

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/Masterminds/squirrel"
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlc"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"time"

	"github.com/go-kratos/kratos/v2/errors"
)

var _ CkbHourlyTransactionStatsModel = (*customCkbHourlyTransactionStatsModel)(nil)

type (
	// CkbHourlyTransactionStatsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customCkbHourlyTransactionStatsModel.
	CkbHourlyTransactionStatsModel interface {
		ckbHourlyTransactionStatsModel
		Upsert(ctx context.Context, data *CkbHourlyTransactionStats) (sql.Result, error)
		GetLatestStats(ctx context.Context) (*CkbHourlyTransactionStats, error)
		GetStatsByDuration(ctx context.Context, duration string) ([]*AggregatedStats, error)
	}

	customCkbHourlyTransactionStatsModel struct {
		*defaultCkbHourlyTransactionStatsModel
	}
)

func (c customCkbHourlyTransactionStatsModel) Upsert(ctx context.Context, data *CkbHourlyTransactionStats) (sql.Result, error) {
	ckbHourlyTransactionStatsIdKey := fmt.Sprintf("%s%v", cacheCkbHourlyTransactionStatsIdPrefix, data.Id)
	ckbHourlyTransactionStatsTimestampKey := fmt.Sprintf("%s%v", cacheCkbHourlyTransactionStatsTimestampPrefix, data.Timestamp)

	return c.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (result sql.Result, err error) {
		query := fmt.Sprintf("insert into %s (%s) values (?, ?, ?) ON DUPLICATE KEY UPDATE transaction_count=values(transaction_count), transaction_capacity=values(transaction_capacity), update_time=now()", c.table, ckbHourlyTransactionStatsRowsExpectAutoSet)

		return conn.ExecCtx(ctx, query, data.Timestamp, data.TransactionCount, data.TransactionCapacity)
	}, ckbHourlyTransactionStatsIdKey, ckbHourlyTransactionStatsTimestampKey)
}

func (c *customCkbHourlyTransactionStatsModel) GetLatestStats(ctx context.Context) (*CkbHourlyTransactionStats, error) {
	var resp CkbHourlyTransactionStats

	rowBuilder := squirrel.Select(ckbHourlyTransactionStatsRows).From(c.table).OrderBy("timestamp desc").Limit(1)
	query, args, _ := rowBuilder.ToSql()

	err := c.QueryRowNoCacheCtx(ctx, &resp, query, args...)
	if err == nil {
		return &resp, nil
	} else if errors.Is(err, sqlc.ErrNotFound) {
		return nil, ErrNotFound
	} else {
		return nil, err
	}
}

func (c *customCkbHourlyTransactionStatsModel) GetStatsByDuration(ctx context.Context, duration string) ([]*AggregatedStats, error) {
	var selectExpr string
	var groupByExpr string

	if duration == "day" || duration == "week" {
		selectExpr = ckbHourlyTransactionStatsRowsExpectAutoSet
	} else {
		selectExpr = "UNIX_TIMESTAMP(DATE(FROM_UNIXTIME(timestamp / 1000))) * 1000 AS timestamp, SUM(transaction_count) AS transaction_count, SUM(transaction_capacity) AS transaction_capacity"
		groupByExpr = "UNIX_TIMESTAMP(DATE(FROM_UNIXTIME(timestamp / 1000))) * 1000"
	}

	now := time.Now().UnixNano() / int64(time.Millisecond)
	var startTime int64

	switch duration {
	case "day":
		startTime = now - MillisecondsPerDay
	case "week":
		startTime = now - 7*MillisecondsPerDay
	case "month":
		startOfMonth := time.Now().AddDate(0, -1, 0)
		startTime = startOfMonth.UnixNano() / int64(time.Millisecond)
	case "year":
		startOfYear := time.Now().AddDate(-1, 0, 0)
		startTime = startOfYear.UnixNano() / int64(time.Millisecond)
	case "all":
		// No additional filtering required for all data
	}

	queryBuilder := squirrel.Select(selectExpr).From(c.table)

	if duration != "all" {
		queryBuilder = queryBuilder.Where(squirrel.GtOrEq{"timestamp": startTime}).Where(squirrel.LtOrEq{"timestamp": now})
	}

	if groupByExpr != "" {
		queryBuilder = queryBuilder.GroupBy(groupByExpr)
	}

	query, args, _ := queryBuilder.OrderBy("timestamp").ToSql()

	rows := make([]*AggregatedStats, 0)
	if err := c.QueryRowsNoCacheCtx(ctx, &rows, query, args...); err != nil {
		return nil, err
	}

	return rows, nil
}

// NewCkbHourlyTransactionStatsModel returns a model for the database table.
func NewCkbHourlyTransactionStatsModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) CkbHourlyTransactionStatsModel {
	return &customCkbHourlyTransactionStatsModel{
		defaultCkbHourlyTransactionStatsModel: newCkbHourlyTransactionStatsModel(conn, c, opts...),
	}
}

type AggregatedStats struct {
	Timestamp           int64   `db:"timestamp"`
	TransactionCount    int64   `db:"transaction_count"`
	TransactionCapacity float64 `db:"transaction_capacity"`
}
