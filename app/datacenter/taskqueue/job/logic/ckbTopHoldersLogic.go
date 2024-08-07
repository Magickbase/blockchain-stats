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
	"time"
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
	totalBalance, err := p.calculateTotalBalance(ctx)
	if err != nil {
		return err
	}

	addresses, err := p.getAddresses(ctx)
	if err != nil {
		return err
	}

	addressIds := extractAddressIds(addresses)
	transactions, err := p.getTransactions(ctx, addressIds)
	if err != nil {
		return err
	}

	topHolders := computeTopHolders(addresses, totalBalance, transactions)
	jsonData, err := json.Marshal(topHolders)
	if err != nil {
		return err
	}

	return p.svcCtx.RedisClient.Set(utils.LeaderBoardTopHolders, string(jsonData))
}

func (p *CkbTopHoldersProcessor) calculateTotalBalance(ctx context.Context) (float64, error) {
	query, args, _ := squirrel.Select("SUM(balance)").From("addresses").ToSql()

	var balance float64
	if err := p.svcCtx.CkbExplorerSqlConn.QueryRowCtx(ctx, &balance, query, args...); err != nil {
		return 0, err
	}

	return balance, nil
}

func (p *CkbTopHoldersProcessor) getAddresses(ctx context.Context) ([]address, error) {
	query, args, _ := squirrel.Select("id, address_hash, balance").
		From("addresses").
		Where(squirrel.Eq{"visible": true}).
		OrderBy("balance desc").
		PlaceholderFormat(squirrel.Dollar).
		Limit(100).ToSql()

	var results []address
	if err := p.svcCtx.CkbExplorerSqlConn.QueryRowsCtx(ctx, &results, query, args...); err != nil {
		return nil, err
	}

	return results, nil
}

func (p *CkbTopHoldersProcessor) getTransactions(ctx context.Context, addressIds []int64) ([]transaction, error) {
	timeRange := generateTopHoldersTimeRange()
	psql := squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)
	clause := "INNER JOIN account_books ON account_books.ckb_transaction_id = ckb_transactions.id INNER JOIN addresses ON addresses.id = account_books.address_id"
	query, args, _ := psql.Select("addresses.id as address_id, COUNT(ckb_transactions.id) as transactions_count, MAX(ckb_transactions.block_timestamp) as latest_block_timestamp").
		From("ckb_transactions").
		JoinClause(clause).
		Where(squirrel.GtOrEq{"ckb_transactions.block_timestamp": timeRange[0]}).
		Where(squirrel.Lt{"ckb_transactions.block_timestamp": timeRange[1]}).
		Where(squirrel.Eq{"addresses.id": addressIds}).
		GroupBy("addresses.id").
		ToSql()

	var results []transaction
	if err := p.svcCtx.CkbExplorerSqlConn.QueryRowsCtx(ctx, &results, query, args...); err != nil {
		return nil, err
	}

	return results, nil
}

func generateTopHoldersTimeRange() []int64 {
	now := time.Now()
	truncatedNow := now.Truncate(time.Hour)
	currentHourTimestamp := truncatedNow.UnixMilli()
	previousDayHour := truncatedNow.Add(-24 * time.Hour)
	previousDayHourTimestamp := previousDayHour.UnixMilli()

	return []int64{previousDayHourTimestamp, currentHourTimestamp}
}

func extractAddressIds(addresses []address) []int64 {
	var ids []int64
	for _, address := range addresses {
		ids = append(ids, address.Id)
	}
	return ids
}

func mapTransactionsByAddressId(transactions []transaction) map[int64]transaction {
	txnMap := make(map[int64]transaction)
	for _, txn := range transactions {
		txnMap[txn.AddressId] = txn
	}
	return txnMap
}

func computeTopHolders(addresses []address, totalBalance float64, transactions []transaction) []topHolder {
	transactionsMap := mapTransactionsByAddressId(transactions)

	var holders []topHolder
	for _, addr := range addresses {
		percentage := addr.Balance / totalBalance
		formattedPercentage, _ := strconv.ParseFloat(fmt.Sprintf("%.8f", percentage), 64)

		txn, exists := transactionsMap[addr.Id]
		if !exists {
			txn = transaction{
				AddressId:            addr.Id,
				TransactionsCount:    0,
				LatestBlockTimestamp: 0,
			}
		}

		holders = append(holders, topHolder{
			address:           addr,
			transaction:       txn,
			BalancePercentage: formattedPercentage,
		})
	}
	return holders
}

type (
	topHolder struct {
		address
		transaction
		BalancePercentage float64 `json:"balance_percentage"`
	}

	address struct {
		Id          int64   `json:"id"`
		AddressHash string  `json:"address_hash"`
		Balance     float64 `json:"balance"`
	}

	transaction struct {
		AddressId            int64 `json:"address_id"`
		TransactionsCount    int64 `json:"transactions_count"`
		LatestBlockTimestamp int64 `json:"latest_block_timestamp"`
	}
)
