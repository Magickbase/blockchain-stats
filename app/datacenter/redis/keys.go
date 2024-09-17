package redis

import "fmt"

const (
	BTCBlockInfo      = "btc:block:%v"
	BTCLastSyncHeight = "btc:last_sync:height"

	BTCCheckInvalidHeight     = "btc:height:check_invalid"
	BTCSyncBlockInfoHeight    = "btc:height:sync_block_info"
	BTCSyncTransactionsHeight = "btc:height:sync_transactions"
	BTCSyncVoutsHeight        = "btc:height:sync_vouts"
	BTCSyncVinsHeight         = "btc:height:sync_vins"

	BTCSyncBlockInfoLock    = "btc:height:sync_block_info:lock"
	BTCSyncTransactionsLock = "btc:height:sync_transactions:lock"
	BTCSyncVoutsHeightLock  = "btc:height:sync_vouts:lock"
	BTCSyncVinsHeightLock   = "btc:height:sync_vins:lock"

	cacheBtcBlockHeightHashPrefix = "cache:btcBlocks:height:hash:%s"
)

func GetBTCBlockInfoKey(height int64) string {
	return fmt.Sprintf(BTCBlockInfo, height)
}

func GetCacheBTCBlockHeightHashPrefix(hash string) string {
	return fmt.Sprintf(cacheBtcBlockHeightHashPrefix, hash)
}
