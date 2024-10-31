package logic

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/svc"
	"github.com/Magickbase/blockchain-stats/app/datacenter/model"
	"github.com/Magickbase/blockchain-stats/app/datacenter/redis"
	jobsvc "github.com/Magickbase/blockchain-stats/app/datacenter/taskqueue/job/svc"
	"github.com/btcsuite/btcd/btcjson"
	"github.com/btcsuite/btcd/btcutil"
	"github.com/hibiken/asynq"
	"github.com/zeromicro/go-zero/core/logx"
	"strconv"
	"sync"
	"time"
)

type BTCSyncVoutsPrevious struct {
	BTCSyncVins
}

func NewBTCSyncVoutsPrevious(svcCtx *svc.ServiceContext, jobCtx *jobsvc.ServiceContext) (processor *BTCSyncVoutsPrevious) {
	processor = &BTCSyncVoutsPrevious{
		BTCSyncVins{
			BTCProcessor{
				svcCtx:    svcCtx,
				jobSvcCtx: jobCtx,
			},
		},
	}

	processor.lostProcessor = processor

	return
}

func (b *BTCSyncVoutsPrevious) ProcessTask(ctx context.Context, t *asynq.Task) error {
	return b.processLostBlockSync(ctx)
}

func (b *BTCSyncVoutsPrevious) GetAllHeights(ctx context.Context) ([]int64, int64, error) {
	highest, err := b.svcCtx.BtcTransactionsModel.GetHighestHeight(ctx)
	if err != nil {
		return nil, 0, err
	}

	step := 10000
	heights := make([]int64, 0)
	for i := int64(0); i < highest; i += int64(step) {
		partialHeight, _ := b.svcCtx.BtcVoutsModel.GetPartialHeight(ctx, i, i+int64(step))
		heights = append(heights, partialHeight...)
	}

	return nil, 0, nil
}

func (b *BTCSyncVoutsPrevious) SaveLostBTCBlocks(ctx context.Context, block *btcjson.GetBlockVerboseTxResult) {
	b.save(ctx, block)
}

type BTCSyncVoutsCurrent struct {
	BTCSyncVouts
}

func NewBTCSyncVoutsCurrent(svcCtx *svc.ServiceContext, jobCtx *jobsvc.ServiceContext) (processor *BTCSyncVoutsCurrent) {
	processor = &BTCSyncVoutsCurrent{
		BTCSyncVouts{
			BTCProcessor{
				svcCtx:    svcCtx,
				jobSvcCtx: jobCtx,
			},
		},
	}

	processor.processor = processor

	return
}

func (b *BTCSyncVoutsCurrent) ProcessTask(ctx context.Context, t *asynq.Task) error {
	if lock, lockErr := b.lock(ctx, redis.BTCSyncVoutsHeightLock); lockErr != nil {
		return lockErr
	} else {
		defer b.unlock(ctx, redis.BTCSyncVoutsHeightLock)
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

type BTCSyncVouts struct {
	BTCProcessor
}

func (b *BTCSyncVouts) save(ctx context.Context, block *btcjson.GetBlockVerboseTxResult) {
	wg := new(sync.WaitGroup)
	for _, tx := range block.Tx {
		for _, vout := range tx.Vout {
			wg.Add(1)
			go func() {
				defer wg.Done()

				voutDb, err := b.svcCtx.BtcVoutsModel.FindOneByTxidIndex(ctx, tx.Txid, int64(vout.N))
				if !errors.Is(err, model.ErrNotFound) {
					logx.Errorf("fail to find vout from the db txid:%s vout %d err: %+v", tx.Txid, vout.N, err)
					return
				}

				scriptPubKey, err := json.Marshal(vout.ScriptPubKey)
				if err != nil {
					logx.Error(err)
					return
				}

				if voutDb == nil {
					if _, err := b.svcCtx.BtcVoutsModel.Insert(ctx, &model.BtcVouts{
						Value:        int64(vout.Value * btcutil.SatoshiPerBitcoin),
						Address:      vout.ScriptPubKey.Address,
						ScriptPubKey: string(scriptPubKey),
						Txid:         tx.Txid,
						Index:        int64(vout.N),
						CreatedAt:    time.Time{},
						UpdatedAt:    time.Time{},
					}); err != nil {
						logx.Error(err)
					}
				} else {
					voutDb.Value = int64(vout.Value * btcutil.SatoshiPerBitcoin)
					voutDb.Address = vout.ScriptPubKey.Address
					voutDb.ScriptPubKey = string(scriptPubKey)
					if err := b.svcCtx.BtcVoutsModel.Update(ctx, voutDb); err != nil {
						logx.Errorf("fail to update the vout to db txid %s vout %d err: %+v", tx.Txid, vout.N, err)
					}
				}
			}()
		}
	}
	wg.Wait()
}

func (b *BTCSyncVouts) GetBTCHeightKey() string {
	return redis.BTCSyncVoutsHeight
}
