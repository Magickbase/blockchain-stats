package utils

const (
	LeaderBoardTimestampKey     string = "cache:leaderBoardTimestamp"
	LeaderBoardAddressKeyPrefix string = "cache:leaderBoardAddress:"
	LeaderBoardScoreKey         string = "cache:leaderBoardScore"
	LeaderBoardTopHolders       string = "cache:leaderBoardTopHolders"
)

func UdtTypeFilterForIndicators() []int64 {
	// {"sudt":0,"m_nft_token":1,"nrc_721_token":2,"spore_cell":3,"omiga_inscription":4,"xudt":5,"xudt_compatible":6,"did_cell":7}
	return []int64{0, 5, 6}
}
