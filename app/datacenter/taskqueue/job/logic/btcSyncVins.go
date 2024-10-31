package logic

import (
	"context"
	"errors"
	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/svc"
	"github.com/Magickbase/blockchain-stats/app/datacenter/model"
	"github.com/Magickbase/blockchain-stats/app/datacenter/redis"
	jobsvc "github.com/Magickbase/blockchain-stats/app/datacenter/taskqueue/job/svc"
	"github.com/btcsuite/btcd/btcjson"
	"github.com/hibiken/asynq"
	"github.com/zeromicro/go-zero/core/logx"
	"strconv"
	"sync"
	"time"
)

type BTCSyncVinsCurrent struct {
	BTCSyncVins
}

func NewBTCSyncVinsCurrent(svcCtx *svc.ServiceContext, jobCtx *jobsvc.ServiceContext) (processor *BTCSyncVinsCurrent) {
	processor = &BTCSyncVinsCurrent{
		BTCSyncVins{
			BTCProcessor{
				svcCtx:    svcCtx,
				jobSvcCtx: jobCtx,
			},
		},
	}

	processor.processor = processor

	return
}

func (b *BTCSyncVinsCurrent) ProcessTask(ctx context.Context, t *asynq.Task) error {
	if lock, lockErr := b.lock(ctx, redis.BTCSyncVinsHeightLock); lockErr != nil {
		return lockErr
	} else {
		defer b.unlock(ctx, redis.BTCSyncVinsHeightLock)
		if !lock {
			return nil
		}
	}

	block, _, err := b.getBTCNextBlockTransactions(ctx)
	if err != nil {
		return err
	} else if block == nil {
		return nil
	}

	b.save(ctx, block)

	if err := b.svcCtx.RedisClient.SetCtx(ctx, b.GetBTCHeightKey(), strconv.Itoa(int(block.Height+1))); err != nil {
		logx.Error(err)
	}

	return nil
}

type BTCSyncVins struct {
	BTCProcessor
}

func (b *BTCSyncVins) save(ctx context.Context, block *btcjson.GetBlockVerboseTxResult) {
	wg := new(sync.WaitGroup)
	for _, tx := range block.Tx {
		for i, vin := range tx.Vin {
			wg.Add(1)
			go func() {
				defer wg.Done()
				previousTxid, previousVout := b.getPreviousOutpoint(vin)
				vout, err := b.svcCtx.BtcVoutsModel.FindOneByTxidIndex(ctx, previousTxid, previousVout)
				if !errors.Is(err, model.ErrNotFound) {
					logx.Errorf("fail to find vout from the db txid:%s vout %d err: %+v", previousTxid, previousVout, err)
					return
				}

				if vout == nil {
					if _, err := b.svcCtx.BtcVoutsModel.Insert(ctx, &model.BtcVouts{
						Txid:          previousTxid,
						Index:         previousVout,
						IsCoinbase:    map[bool]int64{true: 1, false: 2}[vin.IsCoinBase()],
						ConsumedIndex: int64(i),
						ConsumedTxid:  tx.Txid,
						CreatedAt:     time.Time{},
						UpdatedAt:     time.Time{},
					}); err != nil {
						logx.Error(err)
					}
				} else {
					vout.ConsumedIndex = int64(i)
					vout.ConsumedTxid = tx.Txid
					if err := b.svcCtx.BtcVoutsModel.Update(ctx, vout); err != nil {
						errMsg := "fail to update the vout to db txid %s vout %d consumed txid %s index %d err: %+v"
						logx.Errorf(errMsg, vin.Txid, vin.Vout, tx.Txid, i, err)
					}
				}

			}()
		}
	}
	wg.Wait()
}

func (b *BTCSyncVins) getPreviousOutpoint(vin btcjson.Vin) (string, int64) {
	if vin.IsCoinBase() {
		return vin.Coinbase, 0
	} else {
		return vin.Txid, int64(vin.Vout)
	}
}

func (b *BTCSyncVins) GetBTCHeightKey() string {
	return redis.BTCSyncVinsHeight
}
