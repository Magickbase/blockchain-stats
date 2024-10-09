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
	_ BtcVinsModel = (*customBtcVinsModel)(nil)

	cacheTransactionVinsPrefix = "cache:btc_vins:txid:%s"
)

type (
	// BtcVinsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customBtcVinsModel.
	BtcVinsModel interface {
		btcVinsModel

		FindVinsByTxid(context.Context, string) ([]*BtcVins, error)
	}

	customBtcVinsModel struct {
		*defaultBtcVinsModel
	}
)

// NewBtcVinsModel returns a model for the database table.
func NewBtcVinsModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) BtcVinsModel {
	return &customBtcVinsModel{
		defaultBtcVinsModel: newBtcVinsModel(conn, c, opts...),
	}
}

func (b *customBtcVinsModel) FindVinsByTxid(ctx context.Context, txid string) (vins []*BtcVins, err error) {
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

	b.QueryRowsNoCacheCtx(ctx, &vins, sql, args...)

	_ = b.SetCacheWithExpireCtx(ctx, key, vins, 3600*time.Second)

	return
}
