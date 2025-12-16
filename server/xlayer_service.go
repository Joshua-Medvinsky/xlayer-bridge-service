package server

import (
	"context"
	"encoding/hex"

	"github.com/0xPolygon/zkevm-bridge-service/bridgectrl/pb"
	"github.com/0xPolygon/zkevm-bridge-service/log"
)

// GetSmtProof returns the SMT proof for the given deposit index
// Bridge rest API endpoint
func (s *bridgeService) GetSmtProof(ctx context.Context, req *pb.GetSmtProofRequest) (*pb.CommonProofResponse, error) {
	globalExitRoot, merkleProof, rollupMerkleProof, err := s.GetClaimProof(ctx, uint32(req.Index), req.FromChain, nil)
	if err != nil || len(merkleProof) != len(rollupMerkleProof) {
		log.Errorf("GetSmtProof err[%v] merkleProofLen[%v] rollupMerkleProofLen[%v]", err, len(merkleProof), len(rollupMerkleProof))
		var errMsg string
		if err != nil {
			errMsg = err.Error()
		} else {
			errMsg = "proof lengths mismatch"
		}
		return &pb.CommonProofResponse{
			Code: uint32(pb.ErrorCode_ERROR_DEFAULT),
			Msg:  errMsg,
		}, nil
	}
	var (
		proof       []string
		rollupProof []string
	)
	for i := 0; i < len(merkleProof); i++ {
		proof = append(proof, "0x"+hex.EncodeToString(merkleProof[i][:]))
		rollupProof = append(rollupProof, "0x"+hex.EncodeToString(rollupMerkleProof[i][:]))
	}

	return &pb.CommonProofResponse{
		Code: uint32(pb.ErrorCode_ERROR_OK),
		Data: &pb.ProofDetail{
			SmtProof:        proof,
			RollupSmtProof:  rollupProof,
			MainnetExitRoot: globalExitRoot.ExitRoots[0].Hex(),
			RollupExitRoot:  globalExitRoot.ExitRoots[1].Hex(),
		},
	}, nil
}

// GetMainCoins returns the info of the main coins in a network
// Bridge rest API endpoint
// Note: This is a simplified implementation. For full functionality, mainCoinsCache needs to be configured.
func (s *bridgeService) GetMainCoins(ctx context.Context, req *pb.GetMainCoinsRequest) (*pb.CommonCoinsResponse, error) {
	// TODO: Implement mainCoinsCache integration when available
	// For now, return empty list with success code
	log.Warnf("GetMainCoins called for networkId: %v, but mainCoinsCache is not configured", req.NetworkId)
	return &pb.CommonCoinsResponse{
		Code: uint32(pb.ErrorCode_ERROR_OK),
		Data: []*pb.CoinInfo{},
	}, nil
}
