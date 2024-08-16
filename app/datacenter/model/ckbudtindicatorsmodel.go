package model

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/Masterminds/squirrel"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlc"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ CkbUdtIndicatorsModel = (*customCkbUdtIndicatorsModel)(nil)

type (
	// CkbUdtIndicatorsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customCkbUdtIndicatorsModel.
	CkbUdtIndicatorsModel interface {
		ckbUdtIndicatorsModel
		Upsert(ctx context.Context, data *CkbUdtIndicators) (sql.Result, error)
		GetLatestIndicator(ctx context.Context, udtId int64) (*CkbUdtIndicators, error)
	}

	customCkbUdtIndicatorsModel struct {
		*defaultCkbUdtIndicatorsModel
	}
)

// NewCkbUdtIndicatorsModel returns a model for the database table.
func NewCkbUdtIndicatorsModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) CkbUdtIndicatorsModel {
	return &customCkbUdtIndicatorsModel{
		defaultCkbUdtIndicatorsModel: newCkbUdtIndicatorsModel(conn, c, opts...),
	}
}

func (c customCkbUdtIndicatorsModel) Upsert(ctx context.Context, data *CkbUdtIndicators) (sql.Result, error) {
	ckbUdtIndicatorsIdKey := fmt.Sprintf("%s%v", cacheCkbUdtIndicatorsIdPrefix, data.Id)
	ckbUdtIndicatorsUdtIdTimestampKey := fmt.Sprintf("%s%v:%v", cacheCkbUdtIndicatorsUdtIdTimestampPrefix, data.UdtId, data.Timestamp)

	return c.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (result sql.Result, err error) {
		query := fmt.Sprintf("insert into %s (%s) values (?, ?, ?, ?, ?, ?) ON DUPLICATE KEY UPDATE "+
			"transactions_count=values(transactions_count), "+
			"transactions_udt_amount=values(transactions_udt_amount), "+
			"holders_count=values(holders_count), "+
			"holders_percentage_distribution=values(holders_percentage_distribution), "+
			"update_time=now()", c.table, ckbUdtIndicatorsRowsExpectAutoSet)

		return conn.ExecCtx(ctx, query, data.UdtId, data.Timestamp,
			data.TransactionsCount, data.TransactionsUdtAmount, data.HoldersCount, data.HoldersPercentageDistribution)
	}, ckbUdtIndicatorsIdKey, ckbUdtIndicatorsUdtIdTimestampKey)
}

func (c customCkbUdtIndicatorsModel) GetLatestIndicator(ctx context.Context, udtId int64) (*CkbUdtIndicators, error) {
	var resp CkbUdtIndicators

	rowBuilder := squirrel.Select(ckbUdtIndicatorsRows).From(c.table).
		Where(squirrel.Eq{"udt_id": udtId}).
		OrderBy("timestamp desc").Limit(1)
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
