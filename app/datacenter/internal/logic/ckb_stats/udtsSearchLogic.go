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

type UdtsSearchLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// /udts/search
func NewUdtsSearchLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UdtsSearchLogic {
	return &UdtsSearchLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UdtsSearchLogic) UdtsSearch(req *types.CkbUdtsSearchReq) (resp *types.CkbUdtsSearchResp, err error) {
	udtList, err := l.getUdts(req.Q)
	if errors.Is(err, model.ErrNotFound) {
		return nil, v1.ErrorUdtNotFound("search key %s not found", req.Q)
	}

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
			IconFile:                utils.ConvertNullStringToString(udt.IconFile),
			TypeHash:                utils.ConvertNullStringToString(udt.TypeHash),
			H24CkbTransactionsCount: utils.ConvertNullInt64ToInt64(udt.H24CkbTransactionsCount),
		}
	}

	return &types.CkbUdtsSearchResp{Data: data}, nil
}

func (l *UdtsSearchLogic) getUdts(q string) ([]udt, error) {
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
		Limit(50).
		ToSql()

	var udts []udt
	if err := l.svcCtx.CkbExplorerSqlConn.QueryRowsCtx(l.ctx, &udts, query, args...); err != nil {
		return nil, err
	}

	return udts, nil
}
