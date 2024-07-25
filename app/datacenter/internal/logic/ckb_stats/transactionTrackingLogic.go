package ckb_stats

import (
	"context"
	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/svc"
	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/types"
	"github.com/Magickbase/blockchain-stats/app/datacenter/model"
	"github.com/zeromicro/go-zero/core/logx"
	"strconv"
)

type TransactionTrackingLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// /ckb_transaction_tracking
func NewTransactionTrackingLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TransactionTrackingLogic {
	return &TransactionTrackingLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *TransactionTrackingLogic) TransactionTracking(req *types.CkbTransactionTrackingReq) (resp *types.CkbTransactionTrackingResp, err error) {
	statsList, err := l.svcCtx.CkbHourlyTransactionStatsModel.GetStatsByDuration(l.ctx, req.Duration)
	if err != nil {
		return resp, err
	}

	data := make([]types.CkbHourlyTransactionStats, len(statsList))

	for i, stats := range statsList {
		data[i] = convertStats(stats)
	}

	return &types.CkbTransactionTrackingResp{Data: data}, nil
}

func convertStats(stats *model.AggregatedStats) types.CkbHourlyTransactionStats {
	return types.CkbHourlyTransactionStats{
		Timestamp:           stats.Timestamp,
		TransactionCount:    stats.TransactionCount,
		TransactionCapacity: strconv.FormatFloat(stats.TransactionCapacity, 'f', -1, 64),
	}
}
