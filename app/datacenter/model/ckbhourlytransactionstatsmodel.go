package model

import (
	"context"
	"github.com/Masterminds/squirrel"
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlc"
	"github.com/zeromicro/go-zero/core/stores/sqlx"

	"github.com/go-kratos/kratos/v2/errors"
)

var _ CkbHourlyTransactionStatsModel = (*customCkbHourlyTransactionStatsModel)(nil)

type (
	// CkbHourlyTransactionStatsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customCkbHourlyTransactionStatsModel.
	CkbHourlyTransactionStatsModel interface {
		ckbHourlyTransactionStatsModel
		GetLatestTransactionStats(ctx context.Context) (*CkbHourlyTransactionStats, error)
	}

	customCkbHourlyTransactionStatsModel struct {
		*defaultCkbHourlyTransactionStatsModel
	}
)

func (c *customCkbHourlyTransactionStatsModel) GetLatestTransactionStats(ctx context.Context) (*CkbHourlyTransactionStats, error) {
	var resp CkbHourlyTransactionStats

	rowBuilder := squirrel.Select(ckbHourlyTransactionStatsRows).From(c.table).OrderBy("timestamp desc").Limit(1)
	query, args, err := rowBuilder.ToSql()

	if err != nil {
		return nil, err
	}

	err = c.QueryRowNoCacheCtx(ctx, &resp, query, args...)
	if err == nil {
		return &resp, nil
	} else if errors.Is(err, sqlc.ErrNotFound) {
		return nil, ErrNotFound
	} else {
		return nil, err
	}
}

// NewCkbHourlyTransactionStatsModel returns a model for the database table.
func NewCkbHourlyTransactionStatsModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) CkbHourlyTransactionStatsModel {
	return &customCkbHourlyTransactionStatsModel{
		defaultCkbHourlyTransactionStatsModel: newCkbHourlyTransactionStatsModel(conn, c, opts...),
	}
}
