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

type BTCSyncBlockInfo struct {
	BTCProcessor
}

func NewBTCSyncBlockInfo(svcCtx *svc.ServiceContext, jobCtx *jobsvc.ServiceContext) (processor *BTCSyncBlockInfo) {
	processor = &BTCSyncBlockInfo{
		BTCProcessor{
			svcCtx:    svcCtx,
			jobSvcCtx: jobCtx,
		},
	}

	processor.processor = processor

	return
}

func (b *BTCSyncBlockInfo) ProcessTask(ctx context.Context, t *asynq.Task) error {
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

	miners, rewards := b.filterMiners(block.Tx[0].Vout, blockNumber)
	for _, miner := range miners {
		if _, err := b.svcCtx.BtcMinersModel.Insert(ctx, &miner); err != nil {
			logx.Error(err)
		}
	}

	if _, err := b.svcCtx.BtcBlocksModel.Insert(ctx, &model.BtcBlocks{
		Height:       blockNumber,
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

func (b *BTCSyncBlockInfo) GetBTCHeightKey() string {
	return redis.BTCSyncBlockInfoHeight
}
