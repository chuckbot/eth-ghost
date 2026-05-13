package eth

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

type Observer struct {
	client *ethclient.Client
}

func NewObserver(rawURL string) (*Observer, error) {
	client, err := ethclient.Dial(rawURL)
	if err != nil {
		return nil, err
	}
	return &Observer{client: client}, nil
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
			go o.processBlock(header.Number)
		case <-ctx.Done():
			return nil
		}
	}
}

func (o *Observer) processBlock(num *big.Int) {
	fmt.Printf("Nuevo bloque detectado: %s\n", num.String())
}