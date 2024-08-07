//nolint:dupl
package logic

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/svc"
	jobsvc "github.com/Magickbase/blockchain-stats/app/datacenter/taskqueue/job/svc"
	"github.com/Magickbase/blockchain-stats/common/utils"
	"github.com/Masterminds/squirrel"
	"github.com/hibiken/asynq"
	"strconv"
)

type CkbTopHoldersProcessor struct {
	jobSvcCtx *jobsvc.ServiceContext
	svcCtx    *svc.ServiceContext
}

func NewCkbTopHoldersProcessor(svcCtx *svc.ServiceContext, jobSvcCtx *jobsvc.ServiceContext) *CkbTopHoldersProcessor {
	return &CkbTopHoldersProcessor{
		svcCtx:    svcCtx,
		jobSvcCtx: jobSvcCtx,
	}
}

func (p *CkbTopHoldersProcessor) ProcessTask(ctx context.Context, t *asynq.Task) error {
	totalBalance, err := p.getTotalBalance(ctx)
	if err != nil {
		return err
	}

	addresses, err := p.getAddresses(ctx)
	if err != nil {
		return err
	}

	for _, addr := range addresses {
		balancePercentage := addr.Balance / totalBalance
		balancePercentage, _ = strconv.ParseFloat(fmt.Sprintf("%.8f", balancePercentage), 64)
		addr.BalancePercentage = balancePercentage
	}

	jsonData, err := json.Marshal(addresses)
	if err != nil {
		return err
	}

	return p.svcCtx.RedisClient.Set(utils.LeaderBoardTopHolders, string(jsonData))
}

func (p *CkbTopHoldersProcessor) getAddresses(ctx context.Context) ([]*address, error) {
	query, args, _ := squirrel.Select("address_hash, balance, 0 AS balance_percentage").From("addresses").OrderBy("balance desc").Limit(100).ToSql()

	var results []*address
	if err := p.svcCtx.CkbExplorerSqlConn.QueryRowsCtx(ctx, &results, query, args...); err != nil {
		return nil, err
	}

	return results, nil
}

func (p *CkbTopHoldersProcessor) getTotalBalance(ctx context.Context) (float64, error) {
	query, args, _ := squirrel.Select("SUM(balance)").From("addresses").ToSql()

	var balance float64
	if err := p.svcCtx.CkbExplorerSqlConn.QueryRowCtx(ctx, &balance, query, args...); err != nil {
		return 0, err
	}

	return balance, nil
}

type address struct {
	AddressHash       string  `json:"address_hash"`
	Balance           float64 `json:"balance"`
	BalancePercentage float64 `json:"balance_percentage"`
}
