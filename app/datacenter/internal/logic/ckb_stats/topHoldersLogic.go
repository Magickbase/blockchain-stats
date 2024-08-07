package ckb_stats

import (
	"context"
	"encoding/json"
	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/svc"
	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/types"
	"github.com/Magickbase/blockchain-stats/common/utils"
	"github.com/zeromicro/go-zero/core/logx"
	"strconv"
)

type TopHoldersLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// /top_holders
func NewTopHoldersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TopHoldersLogic {
	return &TopHoldersLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *TopHoldersLogic) TopHolders() (resp *types.CkbTopHoldersResp, err error) {
	rds := l.svcCtx.RedisClient
	jsonStr, err := rds.Get(utils.LeaderBoardTopHolders)
	if err != nil {
		return resp, err
	}

	jsonData := []byte(jsonStr)
	var addresses []map[string]interface{}
	if err := json.Unmarshal(jsonData, &addresses); err != nil {
		return resp, err
	}

	data := make([]types.AddressBalance, len(addresses))
	for i, address := range addresses {
		data[i] = types.AddressBalance{
			AddressHash:             address["address_hash"].(string),
			Balance:                 strconv.FormatFloat(address["balance"].(float64), 'f', -1, 64),
			BalancePercentage:       address["balance_percentage"].(float64),
			H24CkbTransactionsCount: address["transactions_count"].(float64),
			LatestBlockTimestamp:    address["latest_block_timestamp"].(float64),
		}
	}

	return &types.CkbTopHoldersResp{Data: data}, nil
}
