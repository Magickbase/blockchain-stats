package model

import (
	"context"
	"github.com/Masterminds/squirrel"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var (
	_ BtcTransactionsModel = (*customBtcTransactionsModel)(nil)

	cacheBlockTransactionPrefix = "cache:btc_transactions:block_height:%d"
)

type (
	// BtcTransactionsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customBtcTransactionsModel.
	BtcTransactionsModel interface {
		btcTransactionsModel

		FindTransactionsPagedByHeight(context.Context, int64, uint64, uint64) ([]BtcTransactions, error)
		CountTransactionByHeight(context.Context, int64) (int64, error)
		HasMoreByHeight(context.Context, int64, int64) (bool, error)
		GetHighestHeight(ctx context.Context) (height int64, err error)
		GetPartialHeight(ctx context.Context, from int64, to int64) (heights []int64, err error)
	}

	customBtcTransactionsModel struct {
		*defaultBtcTransactionsModel
	}
)

// NewBtcTransactionsModel returns a model for the database table.
func NewBtcTransactionsModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) BtcTransactionsModel {
	return &customBtcTransactionsModel{
		defaultBtcTransactionsModel: newBtcTransactionsModel(conn, c, opts...),
	}
}

func (c *customBtcTransactionsModel) CountTransactionByHeight(ctx context.Context, height int64) (amount int64, err error) {
	sql, args, err := squirrel.Select("count(*) as amount").From(c.tableName()).Where(squirrel.Eq{"block_height": height}).ToSql()
	if err != nil {
		logx.Error(err)
		return 0, err
	}

	if err := c.CachedConn.QueryRowNoCacheCtx(ctx, &amount, sql, args...); err != nil {
		logx.Error(err)
		return 0, err
	}

	return
}

func (c *customBtcTransactionsModel) GetHighestHeight(ctx context.Context) (height int64, err error) {
	sql, _, err := squirrel.Select("max(block_height)").From(c.tableName()).ToSql()
	if err != nil {
		return
	}

	err = c.QueryRowNoCacheCtx(ctx, &height, sql)

	return
}

func (c *customBtcTransactionsModel) GetPartialHeight(ctx context.Context, from int64, to int64) (heights []int64, err error) {
	sql, args, err := squirrel.Select("distinct block_height").From(c.tableName()).Where(squirrel.And{
		squirrel.GtOrEq{"height": from}, squirrel.LtOrEq{"height": to},
	}).ToSql()

	err = c.QueryRowsNoCacheCtx(ctx, &heights, sql, args...)

	return
}

func (c *customBtcTransactionsModel) FindTransactionsPagedByHeight(
	ctx context.Context,
	height int64,
	page uint64,
	pageSize uint64,
) (transactions []BtcTransactions, err error) {
	if err = c.GetCacheCtx(ctx, cacheBlockTransactionPrefix, &transactions); err == nil && transactions != nil {
		return
	}

	if page > 0 {
		page -= 1
	}

	sql, args, err := squirrel.
		Select(btcTransactionsRows).
		From(c.tableName()).
		Where(squirrel.Eq{"block_height": height}).
		Offset(page * pageSize).
		Limit(pageSize).
		ToSql()
	if err != nil {
		logx.Error(err)
		return
	}

	if err := c.QueryRowsNoCacheCtx(ctx, &transactions, sql, args...); err != nil {
		logx.Error(err)

		return nil, err
	}

	return
}
func (c *customBtcTransactionsModel) HasMoreByHeight(ctx context.Context, id int64, height int64) (bool, error) {
	nextId := int64(-1)
	sql, args, err := squirrel.
		Select("id").
		From(c.tableName()).
		Where(squirrel.Eq{"block_height": height}).
		Where(squirrel.Gt{"id": id}).
		ToSql()

	if err != nil {
		logx.Error(err)
		return false, err
	}

	if err := c.CachedConn.QueryRowNoCacheCtx(ctx, &nextId, sql, args...); err != nil {
		logx.Error(err)
	}

	return nextId > id, nil
}
