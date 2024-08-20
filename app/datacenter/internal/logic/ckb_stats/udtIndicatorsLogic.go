package ckb_stats

import (
	"context"
	"encoding/json"
	"strconv"

	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/svc"
	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UdtIndicatorsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// /udts/:type_hash/indicators
func NewUdtIndicatorsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UdtIndicatorsLogic {
	return &UdtIndicatorsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UdtIndicatorsLogic) UdtIndicators(req *types.CkbUdtsAnalyzeReq) (resp *types.CkbUdtIndicatorsResp, err error) {
	indicators, err := l.svcCtx.CkbUdtIndicatorsModel.IndicatorList(l.ctx, req.TypeHash)
	if err != nil {
		return resp, err
	}

	data := make([]types.CkbUdtIndicators, len(indicators))
	for i, indicator := range indicators {
		var holdersPercentageDistribution types.CkbHoldersPercentageDistribution
		if err := json.Unmarshal([]byte(indicator.HoldersPercentageDistribution), &holdersPercentageDistribution); err != nil {
			return resp, err
		}

		data[i] = types.CkbUdtIndicators{
			Timestamp:                     indicator.Timestamp,
			TransactionsCount:             indicator.TransactionsCount,
			TransactionsUdtAmount:         strconv.FormatFloat(indicator.TransactionsUdtAmount, 'f', -1, 64),
			HoldersCount:                  indicator.HoldersCount,
			HoldersPercentageDistribution: holdersPercentageDistribution,
		}
	}

	return &types.CkbUdtIndicatorsResp{Data: data}, nil
}
