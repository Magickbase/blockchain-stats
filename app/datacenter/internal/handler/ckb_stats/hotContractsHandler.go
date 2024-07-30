package ckb_stats

import (
	"net/http"

	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/logic/ckb_stats"
	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// /hot_contracts
func HotContractsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := ckb_stats.NewHotContractsLogic(r.Context(), svcCtx)
		resp, err := l.HotContracts()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
