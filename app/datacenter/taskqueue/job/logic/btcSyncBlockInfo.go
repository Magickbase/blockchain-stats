package logic

import (
	"context"
	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/svc"
	"github.com/Magickbase/blockchain-stats/app/datacenter/model"
	"github.com/Magickbase/blockchain-stats/app/datacenter/redis"
	jobsvc "github.com/Magickbase/blockchain-stats/app/datacenter/taskqueue/job/svc"
	"github.com/btcsuite/btcd/btcjson"
	"github.com/btcsuite/btcd/btcutil"
	"github.com/hibiken/asynq"
	"github.com/zeromicro/go-zero/core/logx"
	"strconv"
	"time"
)

type BTCSyncBlockInfoPrevious struct {
	BTCSyncBlockInfo
}

func NewBTCSyncBlockInfoPrevious(svcCtx *svc.ServiceContext, jobCtx *jobsvc.ServiceContext) (processor *BTCSyncBlockInfoPrevious) {
	processor = &BTCSyncBlockInfoPrevious{
		BTCSyncBlockInfo{
			BTCProcessor{
				svcCtx:    svcCtx,
				jobSvcCtx: jobCtx,
			},
		},
	}

	processor.lostProcessor = processor

	return
}

func (b *BTCSyncBlockInfoPrevious) ProcessTask(ctx context.Context, t *asynq.Task) error {
	return b.processLostBlockSync(ctx)
}

func (b *BTCSyncBlockInfoPrevious) SaveLostBTCBlocks(ctx context.Context, block *btcjson.GetBlockVerboseTxResult) {
	if err := b.save(ctx, block); err != nil {
		logx.Error(err)
	}
}

func (b *BTCSyncBlockInfoPrevious) GetAllHeights(ctx context.Context) ([]int64, int64, error) {
	height, err := b.svcCtx.BtcBlocksModel.GetHighestHeight(ctx)
	if err != nil {
		logx.Error(err)
		return nil, height, err
	}

	step := 10000
	heights := make([]int64, 0)
	for i := int64(0); i < height; i += int64(step) {
		partialHeight, _ := b.svcCtx.BtcBlocksModel.GetPartialHeight(ctx, i, i+int64(step))
		heights = append(heights, partialHeight...)
	}

	return heights, height, err
}

type BTCSyncBlockInfoCurrent struct {
	BTCSyncBlockInfo
}

func NewBTCSyncBlockInfoCurrent(svcCtx *svc.ServiceContext, jobCtx *jobsvc.ServiceContext) (processor *BTCSyncBlockInfoCurrent) {
	processor = &BTCSyncBlockInfoCurrent{
		BTCSyncBlockInfo{
			BTCProcessor{
				svcCtx:    svcCtx,
				jobSvcCtx: jobCtx,
			},
		},
	}

	processor.processor = processor

	return
}

func (b *BTCSyncBlockInfoCurrent) GetBTCHeightKey() string {
	return redis.BTCSyncBlockInfoHeight
}

func (b *BTCSyncBlockInfoCurrent) ProcessTask(ctx context.Context, t *asynq.Task) error {
	if lock, lockErr := b.lock(ctx, redis.BTCSyncBlockInfoLock); lockErr != nil {
		return lockErr
	} else {
		defer b.unlock(ctx, redis.BTCSyncBlockInfoLock)
		if !lock {
			return nil
		}
	}

	block, blockNumber, err := b.getBTCNextBlockTransactions(ctx)
	if err != nil {
		logx.Error(err)
		return err
	} else if block == nil {
		return nil
	}

	if err := b.svcCtx.RedisClient.SetCtx(
		ctx, redis.BTCSyncBlockInfoHeight,
		strconv.Itoa(int(blockNumber+1)),
	); err != nil {
		logx.Error(err)
		return err
	}

	if err := b.save(ctx, block); err != nil {
		return err
	}

	return nil
}

type BTCSyncBlockInfo struct {
	BTCProcessor
}

func (b *BTCSyncBlockInfo) save(ctx context.Context, block *btcjson.GetBlockVerboseTxResult) error {
	miners, rewards := b.filterMiners(block.Tx[0].Vout, block.Height)
	for _, miner := range miners {
		if _, err := b.svcCtx.BtcMinersModel.Insert(ctx, &miner); err != nil {
			logx.Error(err)
		}
	}

	if _, err := b.svcCtx.BtcBlocksModel.Insert(ctx, &model.BtcBlocks{
		Height:       block.Height,
		Hash:         block.Hash,
		Rewards:      rewards,
		Version:      int64(block.Version),
		MerkleRoot:   block.MerkleRoot,
		Time:         block.Time,
		Mediantime:   block.Time,
		Nonce:        int64(block.Nonce),
		Bits:         block.Bits,
		Difficulty:   block.Difficulty,
		NTx:          int64(len(block.Tx)),
		Strippedsize: int64(block.StrippedSize),
		Size:         int64(block.Size),
		Weight:       int64(block.Weight),
		CreatedAt:    time.Unix(block.Time, 0),
		UpdatedAt:    time.Now(),
	}); err != nil {
		logx.Error(err)
		return err
	}

	return nil
}

func (b *BTCSyncBlockInfo) filterMiners(vouts []btcjson.Vout, blockHeight int64) (miners []model.BtcMiners, rewards int64) {
	miners = make([]model.BtcMiners, 0)

	for _, vout := range vouts {
		miner := model.BtcMiners{
			BlockHeight: blockHeight,
			Rewards:     int64(vout.Value * btcutil.SatoshiPerBitcoin),
			AddressType: vout.ScriptPubKey.Type,
		}

		switch vout.ScriptPubKey.Type {
		case "pubkeyhash", "scripthash", "witness_v0_keyhash", "witness_v0_scripthash", "witness_v1_taproot":
			miner.Address = vout.ScriptPubKey.Address
		case "pubkey", "multisig":
			miner.Address = vout.ScriptPubKey.Asm
		default:
			continue
		}

		miners = append(miners, miner)

		rewards += int64(vout.Value * btcutil.SatoshiPerBitcoin)
	}

	return
}
