package pgstorage

import (
	"context"
	"math/big"

	"github.com/0xPolygon/zkevm-bridge-service/bridgectrl/pb"
	"github.com/0xPolygon/zkevm-bridge-service/etherman"
	"github.com/ethereum/go-ethereum/common"
	"github.com/lib/pq"
)

// AddDeposit adds new deposit to the storage.
func (p *PostgresStorage) AddDepositXLayer(ctx context.Context, deposit *etherman.Deposit, dbTx interface{}) (uint64, error) {
	const addDepositSQL = "INSERT INTO sync.deposit (leaf_type, network_id, orig_net, orig_addr, amount, dest_net, dest_addr, block_id, deposit_cnt, tx_hash, metadata, dest_contract_addr) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12) RETURNING id"
	e := p.getExecQuerier(dbTx)
	var depositID uint64
	err := e.QueryRow(ctx, addDepositSQL, deposit.LeafType, deposit.NetworkID, deposit.OriginalNetwork, deposit.OriginalAddress, deposit.Amount.String(), deposit.DestinationNetwork, deposit.DestinationAddress, deposit.BlockID, deposit.DepositCount, deposit.TxHash, deposit.Metadata, deposit.DestContractAddress).Scan(&depositID)
	return depositID, err
}

// GetDepositsXLayer gets the deposit list which be smaller than depositCount.
func (p *PostgresStorage) GetDepositsXLayer(ctx context.Context, destAddr string, limit uint, offset uint, messageAllowlist []common.Address, dbTx interface{}) ([]*etherman.Deposit, error) {
	const getDepositsSQL = `
		SELECT d.id, leaf_type, orig_net, orig_addr, amount, dest_net, dest_addr, deposit_cnt, block_id, b.block_num, d.network_id, tx_hash, metadata, ready_for_claim, dest_contract_addr
		FROM sync.deposit as d INNER JOIN sync.block as b ON d.network_id = b.network_id AND d.block_id = b.id
		WHERE dest_addr = $1 AND (leaf_type = 0 OR (leaf_type = 1 AND orig_addr = ANY($4))) AND (d.network_id = $5 OR dest_net = $5)
		ORDER BY d.block_id DESC, d.deposit_cnt DESC LIMIT $2 OFFSET $3`
	allowListBytes := make([][]byte, 0)
	for _, addr := range messageAllowlist {
		allowListBytes = append(allowListBytes, addr.Bytes())
	}
	return p.getDepositList(ctx, getDepositsSQL, dbTx, common.FromHex(destAddr), limit, offset, pq.Array(allowListBytes), 3)
}

func (p *PostgresStorage) getDepositList(ctx context.Context, sql string, dbTx interface{}, args ...interface{}) ([]*etherman.Deposit, error) {
	rows, err := p.getExecQuerier(dbTx).Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}

	deposits := make([]*etherman.Deposit, 0, len(rows.RawValues()))

	for rows.Next() {
		var (
			deposit etherman.Deposit
			amount  string
		)
		err = rows.Scan(&deposit.Id, &deposit.LeafType, &deposit.OriginalNetwork, &deposit.OriginalAddress, &amount, &deposit.DestinationNetwork, &deposit.DestinationAddress,
			&deposit.DepositCount, &deposit.BlockID, &deposit.BlockNumber, &deposit.NetworkID, &deposit.TxHash, &deposit.Metadata, &deposit.ReadyForClaim, &deposit.DestContractAddress)
		if err != nil {
			return nil, err
		}
		deposit.Amount, _ = new(big.Int).SetString(amount, 10) //nolint:gomnd
		deposits = append(deposits, &deposit)
	}

	return deposits, nil
}

// GetMainCoins gets the main coins list for a specific network.
func (p *PostgresStorage) GetMainCoins(ctx context.Context, networkID uint32, dbTx interface{}) ([]*pb.CoinInfo, error) {
	const getMainCoinsSQL = `
		SELECT symbol, name, decimals, chain_id, network_id, logo_link, address
		FROM common.main_coins
		WHERE network_id = $1 AND is_deleted = false
		ORDER BY display_order ASC, id ASC`

	rows, err := p.getExecQuerier(dbTx).Query(ctx, getMainCoinsSQL, networkID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	coins := make([]*pb.CoinInfo, 0)
	for rows.Next() {
		var coin pb.CoinInfo
		var addressBytes []byte
		err = rows.Scan(&coin.Symbol, &coin.Name, &coin.Decimals, &coin.ChainId, &coin.NetworkId, &coin.LogoLink, &addressBytes)
		if err != nil {
			return nil, err
		}
		coin.Address = common.BytesToAddress(addressBytes).Hex()
		coins = append(coins, &coin)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	// Return empty slice instead of nil if no rows found
	if coins == nil {
		coins = []*pb.CoinInfo{}
	}

	return coins, nil
}
