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
	_ BtcMinersModel = (*customBtcMinersModel)(nil)

	cacheBtcBlockMinersPrefix = "cache:btcBlocks:miners:height:%d"
)

type (
	// BtcMinersModel is an interface to be customized, add more methods here,
	// and implement the added methods in customBtcMinersModel.
	BtcMinersModel interface {
		btcMinersModel
		FindByBlockHeight(context.Context, int64) ([]BtcMiners, error)
	}

	customBtcMinersModel struct {
		*defaultBtcMinersModel
	}
)

// NewBtcMinersModel returns a model for the database table.
func NewBtcMinersModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) BtcMinersModel {
	return &customBtcMinersModel{
		defaultBtcMinersModel: newBtcMinersModel(conn, c, opts...),
	}
}

func (c *customBtcMinersModel) FindByBlockHeight(ctx context.Context, blockHeight int64) (miners []BtcMiners, err error) {
	key := fmt.Sprintf(cacheBtcBlockMinersPrefix, blockHeight)

	if err = c.GetCacheCtx(ctx, key, &miners); err != nil {
		logx.Error(err)
	}

	sql, args, err := squirrel.Select(btcMinersRows).From(c.tableName()).Where(squirrel.Eq{"block_height": blockHeight}).ToSql()
	if err != nil {
		logx.Error(err)
		return
	}

	if err := c.QueryRowsNoCacheCtx(ctx, &miners, sql, args...); err != nil {
		logx.Error(err)
		return nil, err
	}

	err = c.SetCacheWithExpireCtx(ctx, fmt.Sprintf(cacheBtcBlockMinersPrefix, blockHeight), miners, 3600*time.Second)

	return
}
