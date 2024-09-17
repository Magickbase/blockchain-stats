package btc

import (
	"net/http"

	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/logic/btc"
	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/svc"
	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/types/btc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func BlockTransactionHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.BlockTransactionRequest
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := btc.NewBlockTransactionLogic(r.Context(), svcCtx)
		resp, err := l.BlockTransaction(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
