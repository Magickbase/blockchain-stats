package redis

import "fmt"

const (
	BTCBlockInfo      = "btc:block:%d"
	BTCLastSyncHeight = "btc:last_sync:height"

	BTCCheckInvalidHeight     = "btc:height:check_invalid"
	BTCSyncBlockInfoHeight    = "btc:height:sync_block_info"
	BTCSyncTransactionsHeight = "btc:height:sync_transactions"
	BTCSyncVoutsHeight        = "btc:height:sync_vouts"
	BTCSyncVinsHeight         = "btc:height:sync_vins"
)

func GetBTCBlockInfoKey(height int64) string {
	return fmt.Sprintf(BTCBlockInfo, height)
}
