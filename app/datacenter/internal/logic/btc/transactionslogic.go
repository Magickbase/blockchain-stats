package btc

import (
	"context"
	btc "github.com/Magickbase/blockchain-stats/app/datacenter/internal/types/btc"
	"sync"

	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/svc"
	"github.com/zeromicro/go-zero/core/logx"
)

type TransactionsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewTransactionsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TransactionsLogic {
	return &TransactionsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *TransactionsLogic) BlockTransactions(
	req *btc.BlockTransactionsRequest,
) (resp *btc.BlockTransactionsResponse, err error) {
	height := req.BlockHeight
	if req.BlockHash != "" {
		if height, err = l.svcCtx.GetBlockHeightByHash(l.ctx, req.BlockHash); err != nil {
			return
		}
	}

	transactions, err := l.svcCtx.BtcTransactionsModel.FindTransactionsPagedByHeight(
		l.ctx,
		height,
		uint64(req.Page),
		uint64(req.PageSize),
	)
	if err != nil {
		return
	}

	resp = &btc.BlockTransactionsResponse{
		Transactions: make([]btc.TransactionResponse, len(transactions)),
		Page: btc.Page{
			Page:     req.Page,
			PageSize: int64(len(transactions)),
		},
	}

	if resp.Page.PageSize == 0 {
		return
	}

	wg := new(sync.WaitGroup)
	wg.Add(2)
	go func() {
		defer wg.Done()
		resp.Page.HasMore, _ = l.svcCtx.BtcTransactionsModel.HasMoreByHeight(l.ctx, transactions[resp.Page.PageSize-1].Id, height)
	}()

	go func() {
		defer wg.Done()
		resp.Page.Total, _ = l.svcCtx.BtcTransactionsModel.CountTransactionByHeight(l.ctx, height)
	}()

	for i, tx := range transactions {
		wg.Add(1)
		go func() {
			defer wg.Done()
			vins, _ := l.getVins(l.ctx, tx.Txid)
			vouts, _ := l.getVouts(l.ctx, tx.Txid)

			resp.Transactions[i] = btc.TransactionResponse{
				Transaction: btc.Transaction{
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
				},
				Vouts: vouts,
				Vins:  vins,
			}
		}()
		wg.Wait()
	}

	return
}

func (l *TransactionsLogic) getVouts(ctx context.Context, txid string) (resp []btc.Vout, err error) {
	vouts, err := l.svcCtx.BtcVoutsModel.FindVoutsByTxid(ctx, txid)
	if err != nil {
		logx.Error(err)
	}

	resp = make([]btc.Vout, len(vouts))
	for i, vout := range vouts {
		resp[i] = btc.Vout{
			Outpoint: btc.Outpoint{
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

func (l *TransactionsLogic) getVins(ctx context.Context, txid string) (resp []btc.Vin, err error) {
	defer func() {
		if err != nil {
			logx.Error(err)
		}
	}()

	vins, err := l.svcCtx.BtcVoutsModel.FindVinsByTxid(ctx, txid)

	resp = make([]btc.Vin, len(vins))
	for j, vin := range vins {
		resp[j] = btc.Vin{
			Consumed_outpoint: btc.Outpoint{
				Txid:  vin.ConsumedTxid,
				Index: vin.ConsumedIndex,
			},
			Vout: btc.Vout{
				Outpoint: btc.Outpoint{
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
