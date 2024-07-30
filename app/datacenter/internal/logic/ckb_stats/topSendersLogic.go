package ckb_stats

import (
	"context"
	"github.com/Magickbase/blockchain-stats/common/utils"
	"github.com/Masterminds/squirrel"
	"strconv"

	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/svc"
	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type TopSendersLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// /ckb_top_senders
func NewTopSendersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TopSendersLogic {
	return &TopSendersLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *TopSendersLogic) TopSenders() (resp *types.CkbTopSendersResp, err error) {
	rds := l.svcCtx.RedisClient
	result, err := rds.ZrevrangeWithScoresByFloat(utils.LeaderBoardScoreKey, 0, 9)
	if err != nil {
		return resp, err
	}

	var addressIds []string
	for _, z := range result {
		addressIds = append(addressIds, z.Key)
	}

	addresses, err := l.getAddresses(addressIds)
	if err != nil {
		return nil, err
	}

	var data []types.AddressCapacity
	for _, z := range result {
		if z.Score != 0 {
			data = append(data, types.AddressCapacity{
				AddressHash: addresses[z.Key],
				Capacity:    strconv.FormatFloat(z.Score, 'f', -1, 64),
			})
		}
	}

	return &types.CkbTopSendersResp{Data: data}, nil
}

func (l *TopSendersLogic) getAddresses(addressId []string) (map[string]string, error) {
	psql := squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)
	query, args, _ := psql.Select("id, address_hash").
		From("addresses").
		Where(squirrel.Eq{"id": addressId}).
		ToSql()

	var addresses []Address
	if err := l.svcCtx.CkbExplorerSqlConn.QueryRowsCtx(l.ctx, &addresses, query, args...); err != nil {
		return nil, err
	}

	addressHashMap := make(map[string]string)
	for _, address := range addresses {
		addressHashMap[address.Id] = address.AddressHash
	}

	return addressHashMap, nil
}

type Address struct {
	Id          string `json:"id"`
	AddressHash string `json:"address_hash"`
}
