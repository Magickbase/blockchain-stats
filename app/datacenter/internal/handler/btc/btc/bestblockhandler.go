package btc

import (
	"net/http"

	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/logic/btc"
	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func BestBlockHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := btc.NewBestBlockLogic(r.Context(), svcCtx)
		resp, err := l.BestBlock()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
