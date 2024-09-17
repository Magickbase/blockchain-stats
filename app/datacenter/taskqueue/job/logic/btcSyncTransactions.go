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

type BtcSyncTransactions struct {
	BTCProcessor
}

func NewBtcSyncTransactions(svcCtx *svc.ServiceContext, jobCtx *jobsvc.ServiceContext) (processor *BtcSyncTransactions) {
	processor = &BtcSyncTransactions{
		BTCProcessor{
			svcCtx:    svcCtx,
			jobSvcCtx: jobCtx,
		},
	}

	processor.processor = processor

	return
}

func (b *BtcSyncTransactions) ProcessTask(ctx context.Context, t *asynq.Task) (err error) {
	if lock, lockErr := b.lock(ctx, redis.BTCSyncTransactionsLock); lockErr != nil {
		return lockErr
	} else {
		defer b.unlock(ctx, redis.BTCSyncTransactionsLock)
		if !lock {
			return nil
		}
	}

	block, _, err := b.getBTCNextBlockTransactions(ctx)
	if err != nil {
		logx.Error(err)
		return err
	} else if block == nil {
		return nil
	}

	totalAmounts := b.calculateTotalBTC(block.Tx)
	for i, tx := range block.Tx {
		if _, err := b.svcCtx.BtcTransactionsModel.Insert(ctx, &model.BtcTransactions{
			Txid:           tx.Txid,
			Hash:           tx.Hash,
			Version:        int64(tx.Version),
			Size:           int64(tx.Size),
			Vsize:          int64(tx.Vsize),
			Weight:         int64(tx.Weight),
			Locktime:       int64(tx.LockTime),
			BlockHeight:    block.Height,
			Index:          int64(i),
			TotalBtcAmount: totalAmounts[tx.Txid],
			CreatedAt:      time.Now(),
			UpdatedAt:      time.Now(),
		}); err != nil {
			logx.Error(err)
		}
	}

	if err := b.svcCtx.RedisClient.SetCtx(ctx, b.GetBTCHeightKey(), strconv.Itoa(int(block.Height+1))); err != nil {
		logx.Error(err)
		return nil
	}

	return nil
}

func (b *BtcSyncTransactions) calculateTotalBTC(txs []btcjson.TxRawResult) map[string]int64 {
	amounts := make(map[string]int64)

	for _, tx := range txs {
		var amount int64 = 0
		for _, vout := range tx.Vout {
			amount += int64(vout.Value * btcutil.SatoshiPerBitcoin)
		}
		amounts[tx.Txid] = amount
	}

	return amounts
}

func (b *BtcSyncTransactions) GetBTCHeightKey() string {
	return redis.BTCSyncTransactionsHeight
}
