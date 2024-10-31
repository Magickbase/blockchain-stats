package logic

import (
	"context"
	"encoding/json"
	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/svc"
	"github.com/Magickbase/blockchain-stats/app/datacenter/redis"
	jobsvc "github.com/Magickbase/blockchain-stats/app/datacenter/taskqueue/job/svc"
	"github.com/btcsuite/btcd/btcjson"
	"github.com/zeromicro/go-zero/core/logx"
	"strconv"
	"time"
)

type IBTCProcessor interface {
	GetBTCHeightKey() string
}

type IBTCLostProcessor interface {
	GetAllHeights(ctx context.Context) ([]int64, int64, error)
	SaveLostBTCBlocks(context.Context, *btcjson.GetBlockVerboseTxResult)
}

type BTCProcessor struct {
	processor     IBTCProcessor
	lostProcessor IBTCLostProcessor
	jobSvcCtx     *jobsvc.ServiceContext
	svcCtx        *svc.ServiceContext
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

func (b *BTCProcessor) getMultipleBlocks(heights []int64) (blocks []*btcjson.GetBlockVerboseTxResult) {
	blocks = make([]*btcjson.GetBlockVerboseTxResult, 0)
	for _, height := range heights {
		logx.Infof("start get block hash of block height %d", height)
		blockHash, err := b.svcCtx.BTCClient.GetBlockHash(height)
		if err != nil {
			logx.Error(err)
		}
		logx.Infof("block hash %s of block height %d", blockHash, height)

		logx.Infof("start get block info of block height %d", height)
		block, err := b.svcCtx.BTCClient.GetBlockVerboseTx(blockHash)
		if err != nil {
			logx.Error(err)
		}
		logx.Infof("block %+v of block height %d", block, height)

		blocks = append(blocks, block)
	}

	return
}

func (b *BTCProcessor) processLostBlockSync(ctx context.Context) error {
	heights, highest, err := b.lostProcessor.GetAllHeights(ctx)
	if err != nil {
		return err
	}

	lostHeights := make([]int64, 0)
	if len(heights) == int(highest)+1 {
		return nil
	}

	next := heights[0]
	for _, height := range heights {
		if height != next {
			for i := next; i < height; i++ {
				lostHeights = append(lostHeights, i)
			}
			next = height
		}
		next++
	}

	for _, block := range b.getMultipleBlocks(lostHeights) {
		b.lostProcessor.SaveLostBTCBlocks(ctx, block)
	}

	return nil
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
