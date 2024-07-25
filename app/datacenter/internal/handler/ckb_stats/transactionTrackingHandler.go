package ckb_stats

import (
	v1 "github.com/Magickbase/blockchain-stats/api/datacenter/v1"
	"github.com/go-playground/validator/v10"
	"net/http"

	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/logic/ckb_stats"
	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/svc"
	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// /ckb_transaction_tracking
func TransactionTrackingHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.CkbTransactionTrackingReq

		if err := httpx.Parse(r, &req); err != nil {
			httpx.Error(w, v1.ErrorInvalidRequestParameters("invalid request parameters: %v", err))

			return
		}

		validate := validator.New()
		if err := validate.Struct(req); err != nil {
			for _, err := range err.(validator.ValidationErrors) {
				if err.Tag() == "oneof" {
					httpx.Error(w, v1.ErrorInvalidCkbTransactionTrackingDuration("duration %s is invalid", req.Duration))
				}
			}

			return
		}

		l := ckb_stats.NewTransactionTrackingLogic(r.Context(), svcCtx)
		resp, err := l.TransactionTracking(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
