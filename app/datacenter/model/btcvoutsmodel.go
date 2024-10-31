package model

import (
	"context"
	"fmt"
	"github.com/Masterminds/squirrel"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"time"
)

var (
	_ BtcVoutsModel = (*customBtcVoutsModel)(nil)

	cacheTransactionVoutsPrefix = "cache:btc_vouts:txid:%s"
)

type (
	// BtcVoutsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customBtcVoutsModel.
	BtcVoutsModel interface {
		btcVoutsModel

		FindVoutsByTxid(context.Context, string) ([]*BtcVouts, error)
		FindVinsByTxid(context.Context, string) ([]*BtcVins, error)
		GetPartialHeight(ctx context.Context, from int64, to int64) (heights []int64, err error)
	}

	customBtcVoutsModel struct {
		*defaultBtcVoutsModel
	}
)

// NewBtcVoutsModel returns a model for the database table.
func NewBtcVoutsModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) BtcVoutsModel {
	return &customBtcVoutsModel{
		defaultBtcVoutsModel: newBtcVoutsModel(conn, c, opts...),
	}
}

func (c *customBtcVoutsModel) GetPartialHeight(ctx context.Context, from int64, to int64) (heights []int64, err error) {
	sql, args, err := squirrel.
		Select("distinct block_height").
		From(c.tableName()).
		JoinClause("LEFT JOIN `btc_transactions` ON `btc_transactions`.`txid`=`btc_vouts`.`txid`").
		Where(squirrel.And{
			squirrel.GtOrEq{"btc_transactions.block_height": from},
			squirrel.LtOrEq{"btc_transactions.block_height": to},
		}).
		ToSql()

	err = c.QueryRowNoCacheCtx(ctx, &heights, sql, args...)

	return
}

func (c *customBtcVoutsModel) FindVoutsByTxid(ctx context.Context, txid string) (vouts []*BtcVouts, err error) {
	key := fmt.Sprintf(cacheTransactionVoutsPrefix, txid)
	if err = c.GetCacheCtx(ctx, key, &vouts); err == nil && vouts != nil {
		return
	}

	sql, args, err := squirrel.
		Select(btcVoutsRows).
		From(c.tableName()).
		Where(squirrel.Eq{"txid": txid}).
		ToSql()
	if err != nil {
		logx.Error(err)
		return
	}

	if err := c.QueryRowsNoCacheCtx(ctx, &vouts, sql, args...); err != nil {
		logx.Error(err)
		return nil, err
	}

	_ = c.SetCacheWithExpireCtx(ctx, key, vouts, 3600*time.Second)

	return
}

func (b *customBtcVoutsModel) FindVinsByTxid(ctx context.Context, txid string) (vins []*BtcVins, err error) {
	key := fmt.Sprintf(cacheTransactionVinsPrefix, txid)
	if err = b.GetCacheCtx(ctx, key, &vins); err == nil && vins != nil {
		return
	}

	sql, args, err := squirrel.
		Select(btcVinsRows).
		From(b.tableName()).
		Where(squirrel.Eq{"consumed_txid": txid}).
		ToSql()

	if err != nil {
		logx.Error(err)
		return
	}

	if err := b.QueryRowsNoCacheCtx(ctx, &vins, sql, args...); err != nil {
		logx.Error(err)
		return nil, err
	}

	_ = b.SetCacheWithExpireCtx(ctx, key, vins, 86400*time.Second)

	return
}
