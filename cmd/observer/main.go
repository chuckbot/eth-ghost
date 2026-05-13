package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/tu-usuario/eth-ghost/internal/eth"
	"github.com/spf13/viper"
)

func main() {
	// 1. Configuración con Viper
	viper.SetDefault("ETH_RPC_URL", "wss://mainnet.infura.io/ws/v3/YOUR_KEY")
	viper.AutomaticEnv()

	rpcURL := viper.GetString("ETH_RPC_URL")

	// 2. Inicializar el Observador
	observer, err := eth.NewObserver(rpcURL)
	if err != nil {
		log.Fatalf("Ethereum connection error: %v", err)
	}

	// 3. Contexto con cancelación para Graceful Shutdown
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Println("GHOst: Observer starting. waiting for blocks...")

	// 4. Ejecutar el observador en una goroutine
	go func() {
		if err := observer.WatchBlocks(ctx); err != nil {
			log.Printf("Error in block stream: %v", err)
			stop() // If the stream fails, we initiate shutdown
		}
	}()

	// 5. Blocking until we receive a shutdown signal
	<-ctx.Done()
	log.Println("GHOst: Shutting down service gracefully...")
	
	// Simulation of resource cleanup (databases, cache)
	_, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	log.Println("GHOst: Service stopped.")