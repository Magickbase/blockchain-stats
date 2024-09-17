package btc

import (
	"context"
	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/types/btc"
	"sync"

	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/svc"
	"github.com/zeromicro/go-zero/core/logx"
)

type TransactionLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewTransactionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TransactionLogic {
	return &TransactionLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *TransactionLogic) Transaction(
	req *types.TransactionRequest,
) (resp *types.TransactionResponse, err error) {
	resp = new(types.TransactionResponse)
	tx, err := l.svcCtx.BtcTransactionsModel.FindOneByTxid(l.ctx, req.Txid)
	if err != nil {
		logx.Error(err)
		return
	}

	wg := new(sync.WaitGroup)
	wg.Add(2)
	go func() {
		defer wg.Done()
		resp.Vins, _ = l.getVins(l.ctx, tx.Txid)
	}()
	go func() {
		defer wg.Done()
		resp.Vouts, _ = l.getVouts(l.ctx, tx.Txid)
	}()
	wg.Wait()

	resp.Transaction = types.Transaction{
		Txid:        tx.Txid,
		Hash:        tx.Hash,
		Version:     tx.Version,
		Size:        tx.Size,
		Vsize:       tx.Vsize,
		Weight:      tx.Weight,
		Locktime:    tx.Locktime,
		BlockHeight: tx.BlockHeight,
		Index:       tx.Index,
		Value:       tx.TotalBtcAmount,
	}

	return
}

func (l *TransactionLogic) getVouts(ctx context.Context, txid string) (resp []types.Vout, err error) {
	defer func() {
		if err != nil {
			logx.Error(err)
		}
	}()

	vouts, err := l.svcCtx.BtcVoutsModel.FindVoutsByTxid(ctx, txid)

	resp = make([]types.Vout, len(vouts))
	for i, vout := range vouts {
		resp[i] = types.Vout{
			Outpoint: types.Outpoint{
				Txid:  vout.Txid,
				Index: vout.Index,
			},
			Status:  vout.Status,
			Value:   vout.Value,
			Address: vout.Address,
		}
	}

	return
}

func (l *TransactionLogic) getVins(ctx context.Context, txid string) (resp []types.Vin, err error) {
	defer func() {
		if err != nil {
			logx.Error(err)
		}
	}()

	vins, err := l.svcCtx.BtcVoutsModel.FindVinsByTxid(ctx, txid)

	resp = make([]types.Vin, len(vins))
	for j, vin := range vins {
		resp[j] = types.Vin{
			Consumed_outpoint: types.Outpoint{
				Txid:  vin.ConsumedTxid,
				Index: vin.ConsumedIndex,
			},
			Vout: types.Vout{
				Outpoint: types.Outpoint{
					Txid:  vin.Txid,
					Index: vin.Index,
				},
				Status:  vin.Status,
				Value:   vin.Value,
				Address: vin.Address,
			},
		}
	}

	return
}
