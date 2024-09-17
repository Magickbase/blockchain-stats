package btc

import (
	"context"
	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/svc"
	btc "github.com/Magickbase/blockchain-stats/app/datacenter/internal/types/btc"
	"github.com/Magickbase/blockchain-stats/app/datacenter/model"
	"github.com/zeromicro/go-zero/core/logx"
	"strconv"
	"sync"
)

type BlockLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewBlockLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BlockLogic {
	return &BlockLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (b *BlockLogic) Block(req *btc.BlockRequest) (resp *btc.BlockResponse, err error) {
	var block *model.BtcBlocks
	var miners []model.BtcMiners

	defer func() {

	}()

	wg := sync.WaitGroup{}
	wg.Add(1)
	go func() {
		defer wg.Done()
		block, err = b.getBlock(b.ctx, req.BlockHeight, req.BlockHash)
		if err != nil {
			logx.Error(err)
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		miners, err = b.getMiners(b.ctx, req.BlockHeight, req.BlockHash)
		if err != nil {
			logx.Error(err)
		}
	}()
	wg.Wait()

	if block != nil {
		minersAddress := make([]string, len(miners))
		for i, miner := range miners {
			minersAddress[i] = miner.Address
		}

		resp = &btc.BlockResponse{Block: btc.Block{
			Height:       block.Height,
			Hash:         block.Hash,
			Reward:       block.Rewards,
			Miners:       minersAddress,
			Version:      strconv.Itoa(int(block.Version)),
			MerkleRoot:   block.MerkleRoot,
			Time:         block.Time,
			Mediantime:   block.Mediantime,
			Nonce:        block.Nonce,
			Bits:         block.Bits,
			Difficulty:   block.Difficulty,
			Chainwork:    block.Chainwork,
			NTx:          block.NTx,
			Strippedsize: block.Strippedsize,
			Size:         block.Size,
			Weight:       block.Weight,
		}}
	}

	return
}

func (b *BlockLogic) getMiners(ctx context.Context, height int64, hash string) (miners []model.BtcMiners, err error) {
	if hash != "" {
		height, err = b.svcCtx.BtcBlocksModel.GetBlockHeightByHash(ctx, hash)
	}

	if miners, err = b.svcCtx.BtcMinersModel.FindByBlockHeight(ctx, height); err != nil {
		return
	}

	return
}

func (b *BlockLogic) getBlock(ctx context.Context, height int64, hash string) (block *model.BtcBlocks, err error) {
	if hash == "" {
		if block, err = b.svcCtx.BtcBlocksModel.FindOne(ctx, height); err != nil {
			return
		}
	} else {
		if block, err = b.getBlockByHash(ctx, hash); err != nil {
			return
		}
	}

	return
}

func (b *BlockLogic) getBlockByHash(ctx context.Context, hash string) (block *model.BtcBlocks, err error) {
	if block, err = b.svcCtx.BtcBlocksModel.FindOneByHash(ctx, hash); err != nil {
		logx.Error(err)
	}

	return
}
