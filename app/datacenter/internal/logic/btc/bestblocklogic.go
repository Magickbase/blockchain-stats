package btc

import (
	"context"
	"encoding/json"
	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/svc"
	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/types/btc"
	"github.com/Magickbase/blockchain-stats/app/datacenter/redis"
	"github.com/btcsuite/btcd/btcjson"

	"github.com/zeromicro/go-zero/core/logx"
)

type BestBlockLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewBestBlockLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BestBlockLogic {
	return &BestBlockLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *BestBlockLogic) BestBlock() (resp *types.BlockResponse, err error) {
	blockHash, err := l.svcCtx.BTCClient.GetBestBlockHash()
	if err != nil {
		logx.Error(err)
		return
	}

	blockHeader, err := l.svcCtx.BTCClient.GetBlockHeaderVerbose(blockHash)
	if err != nil {
		logx.Error(err)
		return
	}

	resp = &types.BlockResponse{Block: types.Block{
		Height: int64(blockHeader.Height),
		Hash:   blockHash.String(),
	}}

	return
}

func (l *BestBlockLogic) getBTCBlockTransactionsFromRedis(
	ctx context.Context,
	blockNumber int64,
) (*btcjson.GetBlockVerboseTxResult, error) {
	var block *btcjson.GetBlockVerboseTxResult
	blockJson, err := l.svcCtx.RedisClient.GetCtx(ctx, redis.GetBTCBlockInfoKey(blockNumber))
	if err != nil || blockJson == "" {
		return nil, err
	}

	if err := json.Unmarshal([]byte(blockJson), &block); err != nil {
		return nil, err
	}

	return block, err
}
