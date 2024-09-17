package logic

import (
	"context"
	"encoding/json"
	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/svc"
	"github.com/Magickbase/blockchain-stats/app/datacenter/redis"
	jobsvc "github.com/Magickbase/blockchain-stats/app/datacenter/taskqueue/job/svc"
	"github.com/btcsuite/btcd/btcjson"
	"strconv"
	"time"
)

type IBTCProcessor interface {
	GetBTCHeightKey() string
}

type BTCProcessor struct {
	processor IBTCProcessor
	jobSvcCtx *jobsvc.ServiceContext
	svcCtx    *svc.ServiceContext
}

func (b *BTCProcessor) getBTCBlockTransactionsFromRedis(
	ctx context.Context,
	blockNumber int64,
) (*btcjson.GetBlockVerboseTxResult, error) {
	var block *btcjson.GetBlockVerboseTxResult
	blockJson, err := b.svcCtx.RedisClient.GetCtx(ctx, redis.GetBTCBlockInfoKey(blockNumber))
	if err != nil || blockJson == "" {
		return nil, err
	}

	if err := json.Unmarshal([]byte(blockJson), &block); err != nil {
		return nil, err
	}

	return block, err
}

func (b *BTCProcessor) getBTCNextBlockTransactions(
	ctx context.Context,
) (*btcjson.GetBlockVerboseTxResult, int64, error) {
	blockNumber, err := b.getBTCNextBlockNumber(ctx)
	if err != nil {
		return nil, blockNumber, err
	}

	block, err := b.getBTCBlockTransactionsFromRedis(ctx, blockNumber)
	if err != nil {
		return nil, blockNumber, err
	}

	if block == nil {
		return nil, 0, nil
	}

	return block, blockNumber, nil
}

func (b *BTCProcessor) getBTCNextBlockNumber(ctx context.Context) (int64, error) {
	blockNumber, err := b.svcCtx.RedisClient.GetCtx(ctx, b.processor.GetBTCHeightKey())
	if err != nil || blockNumber == "" {
		return 0, err
	}

	intBlockNumber, err := strconv.Atoi(blockNumber)
	if err != nil {
		return 0, err
	}

	return int64(intBlockNumber), nil
}

func (b *BTCProcessor) lock(ctx context.Context, key string) (locked bool, err error) {
	n, err := b.svcCtx.RedisClient.IncrbyCtx(ctx, key, 1)
	if err != nil || n > 1 {
		return
	}

	_ = b.svcCtx.RedisClient.ExpireCtx(ctx, key, int(time.Second*300))

	return true, err
}

func (b *BTCProcessor) unlock(ctx context.Context, key string) {
	_, _ = b.svcCtx.RedisClient.DecrbyCtx(ctx, key, 1)
}
