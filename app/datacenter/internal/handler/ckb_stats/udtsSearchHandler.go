package ckb_stats

import (
	v1 "github.com/Magickbase/blockchain-stats/api/datacenter/v1"
	"net/http"

	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/logic/ckb_stats"
	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/svc"
	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// /udts/search
func UdtsSearchHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.CkbUdtsSearchReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.Error(w, v1.ErrorInvalidRequestParameters("invalid request parameters: %v", err))

			return
		}

		l := ckb_stats.NewUdtsSearchLogic(r.Context(), svcCtx)
		resp, err := l.UdtsSearch(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
