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
		GetLatestIndicator(ctx context.Context, typeHash string) (*CkbUdtIndicators, error)
		IndicatorList(ctx context.Context, typeHash string) ([]*CkbUdtIndicators, error)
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
	ckbUdtIndicatorsTypeHashTimestampKey := fmt.Sprintf("%s%v:%v", cacheCkbUdtIndicatorsTypeHashTimestampPrefix, data.TypeHash, data.Timestamp)

	return c.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (result sql.Result, err error) {
		query := fmt.Sprintf("insert into %s (%s) values (?, ?, ?, ?, ?, ?) ON DUPLICATE KEY UPDATE "+
			"transactions_count=values(transactions_count), "+
			"transactions_udt_amount=values(transactions_udt_amount), "+
			"holders_count=values(holders_count), "+
			"holders_percentage_distribution=values(holders_percentage_distribution), "+
			"update_time=now()", c.table, ckbUdtIndicatorsRowsExpectAutoSet)

		return conn.ExecCtx(ctx, query, data.TypeHash, data.Timestamp,
			data.TransactionsCount, data.TransactionsUdtAmount, data.HoldersCount, data.HoldersPercentageDistribution)
	}, ckbUdtIndicatorsIdKey, ckbUdtIndicatorsTypeHashTimestampKey)
}

func (c customCkbUdtIndicatorsModel) GetLatestIndicator(ctx context.Context, typeHash string) (*CkbUdtIndicators, error) {
	var resp CkbUdtIndicators

	rowBuilder := squirrel.Select(ckbUdtIndicatorsRows).From(c.table).
		Where(squirrel.Eq{"type_hash": typeHash}).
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

func (c customCkbUdtIndicatorsModel) IndicatorList(ctx context.Context, typeHash string) ([]*CkbUdtIndicators, error) {
	indicatorList := make([]*CkbUdtIndicators, 0)
	query, args, _ := squirrel.Select("*").From(c.table).Where(squirrel.Eq{"type_hash": typeHash}).OrderBy("timestamp asc").ToSql()

	if err := c.QueryRowsNoCacheCtx(ctx, &indicatorList, query, args...); err != nil {
		return nil, err
	} else {
		return indicatorList, nil
	}
}
