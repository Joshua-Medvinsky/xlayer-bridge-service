package etherman

import (
	"context"
	"time"

	"github.com/ethereum/go-ethereum/core/types"

	"github.com/0xPolygonHermez/zkevm-bridge-service/log"
)

func (etherMan *Client) getFullBlockTime(vLog types.Log) time.Time {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	header, err := etherMan.EtherClient.HeaderByHash(ctx, vLog.BlockHash)
	if err != nil {
		log.Warnf("error getting block header. BlockNumber: %d. Error: %v", vLog.BlockNumber, err)
		return time.Now()
	}
	return time.Unix(int64(header.Time), 0)
}
