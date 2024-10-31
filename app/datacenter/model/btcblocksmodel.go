package model

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/Magickbase/blockchain-stats/app/datacenter/redis"
	"github.com/Masterminds/squirrel"
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"time"
)

var (
	_ BtcBlocksModel = (*customBtcBlocksModel)(nil)

	cacheBtcBlockHashPrefix       = "cache:btcBlocks:hash:%s"
	cacheBtcBlockHeightHashPrefix = "cache:btcBlocks:height:hash:%s"
)

type (
	// BtcBlocksModel is an interface to be customized, add more methods here,
	// and implement the added methods in customBtcBlocksModel.
	BtcBlocksModel interface {
		btcBlocksModel
		FindOneByHash(ctx context.Context, hash string) (*BtcBlocks, error)
		GetBlockHeightByHash(ctx context.Context, hash string) (height int64, err error)
		GetHighestHeight(ctx context.Context) (height int64, err error)
		GetPartialHeight(ctx context.Context, from int64, to int64) (heights []int64, err error)
	}

	customBtcBlocksModel struct {
		*defaultBtcBlocksModel
	}
)

// NewBtcBlocksModel returns a model for the database table.
func NewBtcBlocksModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) BtcBlocksModel {
	return &customBtcBlocksModel{
		defaultBtcBlocksModel: newBtcBlocksModel(conn, c, opts...),
	}
}

func (c *customBtcBlocksModel) GetBlockHeightByHashFromCache(
	ctx context.Context,
	hash string,
) (height int64, err error) {
	err = c.GetCacheCtx(ctx, fmt.Sprintf(cacheBtcBlockHeightHashPrefix, hash), &height)

	return
}

func (c *customBtcBlocksModel) GetBlockHeightByHash(ctx context.Context, hash string) (height int64, err error) {
	if height, err = c.GetBlockHeightByHashFromCache(ctx, hash); err == nil {
		return
	}

	block, err := c.FindOneByHash(ctx, hash)
	if err != nil {
		return
	}

	if block == nil {
		return -1, nil
	}

	_ = c.SetCacheWithExpireCtx(ctx, fmt.Sprintf(cacheBtcBlockHeightHashPrefix, hash), block.Height, 3600*time.Second)

	return block.Height, nil
}

func (c *customBtcBlocksModel) GetPartialHeight(ctx context.Context, from int64, to int64) (heights []int64, err error) {
	sql, args, err := squirrel.Select("height").From(c.tableName()).Where(squirrel.And{
		squirrel.GtOrEq{"height": from}, squirrel.LtOrEq{"height": to},
	}).ToSql()

	err = c.QueryRowsNoCacheCtx(ctx, &heights, sql, args...)

	return
}

func (c *customBtcBlocksModel) GetHighestHeight(ctx context.Context) (height int64, err error) {
	sql, _, err := squirrel.Select("max(height) as height").From(c.tableName()).ToSql()
	if err != nil {
		return 0, err
	}

	err = c.QueryRowNoCacheCtx(ctx, &height, sql)

	return
}

func (c *customBtcBlocksModel) FindOneByHash(ctx context.Context, hash string) (block *BtcBlocks, err error) {
	var height int64
	if height, err = c.GetBlockHeightByHashFromCache(ctx, hash); err == nil {
		if block, err = c.FindOne(ctx, height); err != nil {
			return
		}

		return
	}

	sql, args, err := squirrel.Select(btcBlocksRows).From(c.tableName()).Where(squirrel.Eq{"hash": hash}).ToSql()
	if err != nil {
		return
	}

	block = new(BtcBlocks)
	if err = c.QueryRowNoCacheCtx(ctx, block, sql, args...); err != nil {
		return
	}

	data, _ := json.Marshal(block)
	err = c.CachedConn.SetCacheWithExpireCtx(
		ctx,
		fmt.Sprintf(cacheBtcBlockHashPrefix, hash),
		string(data),
		3600*time.Second,
	)

	err = c.CachedConn.SetCacheWithExpireCtx(
		ctx,
		redis.GetCacheBTCBlockHeightHashPrefix(hash),
		block.Height,
		3600*time.Second,
	)

	return
}
