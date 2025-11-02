package synchronizer

import (
	"github.com/0xPolygon/zkevm-bridge-service/etherman"
	"github.com/0xPolygon/zkevm-bridge-service/xlayer/utils/messagebridge"
)

var (
	// Related to filtering large transactions
	largeTxUsdLimit uint64 = 100000
)

func (s *ClientSynchronizer) beforeProcessDeposit(deposit *etherman.Deposit) {
	messagebridge.ReplaceDepositDestAddresses(deposit)
}

func (s *ClientSynchronizer) afterProcessDeposit(deposit *etherman.Deposit, depositID uint64, dbTx interface{}) error {
	// Replace the USDC info here so that the metrics can report the correct token info
	messagebridge.ReplaceDepositInfo(deposit, true)

	return nil
}
