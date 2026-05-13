package eth

import (
	"context"
	"log"
	"math/big"

	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

type Observer struct {
	client *ethclient.Client
	Oracle *GasOracle
}

func NewObserver(rawURL string, oracle *GasOracle) (*Observer, error) {
	client, err := ethclient.Dial(rawURL)
	if err != nil {
		return nil, err
	}
	return &Observer{
		client: client,
		Oracle: oracle,
	}, nil
}

func (o *Observer) WatchBlocks(ctx context.Context) error {
	headers := make(chan *types.Header)
	sub, err := o.client.SubscribeNewHead(ctx, headers)
	if err != nil {
		return err
	}

	for {
		select {
		case err := <-sub.Err():
			return err
		case header := <-headers:
			// run block processing in a separate goroutine to avoid blocking the subscription loop
			go o.processBlock(header)
		case <-ctx.Done():
			return nil
		}
	}
}

func (o *Observer) processBlock(header *types.Header) {
	// EIP-1559: the base fee is included in the block header. We can use it to update our gas oracle.
	if header.BaseFee != nil {
		o.Oracle.UpdatePrice(header.BaseFee)
		
		// Convert to Gwei for logging
		gwei := new(big.Float).SetInt(o.Oracle.GetAverage())
		gwei.Quo(gwei, big.NewFloat(1e9))
		
		log.Printf("Bloque #%s | Promedio Gas (5 blks): %.2f Gwei", header.Number.String(), gwei)
	}
}