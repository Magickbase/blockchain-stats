package ckb_stats

import (
	"context"
	"database/sql"
	"encoding/hex"
	"fmt"
	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/svc"
	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/types"
	"github.com/Magickbase/blockchain-stats/common/utils"
	"github.com/Masterminds/squirrel"
	"github.com/zeromicro/go-zero/core/logx"
)

type HotContractsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// /hot_contracts
func NewHotContractsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *HotContractsLogic {
	return &HotContractsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *HotContractsLogic) HotContracts() (resp *types.CkbTopUdtsResp, err error) {
	udtList, err := l.getUdts()
	if err != nil {
		return nil, err
	}

	data := make([]types.CkbUdt, len(udtList))
	for i, udt := range udtList {
		data[i] = types.CkbUdt{
			CodeHash:                fmt.Sprintf("0x%v", hex.EncodeToString(udt.CodeHash)),
			HashType:                udt.HashType,
			Args:                    udt.Args,
			FullName:                utils.ConvertNullStringToString(udt.FullName),
			Symbol:                  utils.ConvertNullStringToString(udt.Symbol),
			H24CkbTransactionsCount: utils.ConvertNullInt64ToInt64(udt.H24CkbTransactionsCount),
			IconFile:                utils.ConvertNullStringToString(udt.IconFile),
			TypeHash:                utils.ConvertNullStringToString(udt.TypeHash),
		}
	}

	return &types.CkbTopUdtsResp{Data: data}, nil
}

func (l *HotContractsLogic) getUdts() ([]udt, error) {
	psql := squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)
	query, args, _ := psql.Select("*").
		From("udts").
		Where(squirrel.Eq{"published": true}).
		OrderBy("h24_ckb_transactions_count desc").
		Limit(10).
		ToSql()

	var udts []udt
	if err := l.svcCtx.CkbExplorerSqlConn.QueryRowsCtx(l.ctx, &udts, query, args...); err != nil {
		return nil, err
	}

	return udts, nil
}

type udt struct {
	CodeHash                []byte         `db:"code_hash"`
	HashType                string         `db:"hash_type"`
	Args                    string         `db:"args"`
	FullName                sql.NullString `db:"full_name"`
	Symbol                  sql.NullString `db:"symbol"`
	H24CkbTransactionsCount sql.NullInt64  `db:"h24_ckb_transactions_count"`
	IconFile                sql.NullString `db:"icon_file"`
	TypeHash                sql.NullString `db:"type_hash"`
}
