package utils

const (
	MainNetworkId   = 0
	RollupNetworkId = 3
)

func GetMainNetworkId() uint {
	return MainNetworkId
}

func GetRollupNetworkId() uint {
	return RollupNetworkId
}
