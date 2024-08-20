package ckb_stats

import (
	"context"
	"encoding/hex"
	"fmt"
	v1 "github.com/Magickbase/blockchain-stats/api/datacenter/v1"
	"github.com/Magickbase/blockchain-stats/app/datacenter/model"
	"github.com/Magickbase/blockchain-stats/common/utils"
	"github.com/Masterminds/squirrel"
	"strings"

	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/svc"
	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/types"

	"github.com/pkg/errors"
	"github.com/zeromicro/go-zero/core/logx"
)

type UdtsAnalyzeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUdtsAnalyzeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UdtsAnalyzeLogic {
	return &UdtsAnalyzeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UdtsAnalyzeLogic) UdtsAnalyze(req *types.CkbUdtsAnalyzeReq) (resp *types.CkbUdtsAnalyzeResp, err error) {
	udt, err := l.getUdt(req.Q)
	if errors.Is(err, model.ErrNotFound) {
		return nil, v1.ErrorUdtNotFound("search key %s not found", req.Q)
	}

	if err != nil {
		return nil, err
	}

	return &types.CkbUdtsAnalyzeResp{Data: types.CkbUdt{
		CodeHash:                fmt.Sprintf("0x%v", hex.EncodeToString(udt.CodeHash)),
		HashType:                udt.HashType,
		Args:                    udt.Args,
		FullName:                utils.ConvertNullStringToString(udt.FullName),
		Symbol:                  utils.ConvertNullStringToString(udt.Symbol),
		IconFile:                utils.ConvertNullStringToString(udt.IconFile),
		TypeHash:                utils.ConvertNullStringToString(udt.TypeHash),
		H24CkbTransactionsCount: utils.ConvertNullInt64ToInt64(udt.H24CkbTransactionsCount),
	}}, nil
}

func (l *UdtsAnalyzeLogic) getUdt(q string) (*udt, error) {
	psql := squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)
	query, args, _ := psql.Select("*").
		From("udts").
		Where(squirrel.Eq{"published": true}).
		Where(squirrel.Eq{"udt_type": utils.UdtTypeFilterForIndicators()}).
		Where(squirrel.Or{
			squirrel.Like{"LOWER(full_name)": strings.ToLower(fmt.Sprint("%", q, "%"))},
			squirrel.Like{"LOWER(symbol)": strings.ToLower(fmt.Sprint("%", q, "%"))},
			squirrel.Eq{"type_hash": q},
		}).
		Limit(1).
		ToSql()

	var udt udt
	if err := l.svcCtx.CkbExplorerSqlConn.QueryRowCtx(l.ctx, &udt, query, args...); err != nil {
		return nil, err
	}

	return &udt, nil
}
