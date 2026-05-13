package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/chuckbot/eth-ghost/internal/eth"
	"github.com/spf13/viper"
)

func main() {
	viper.SetConfigFile(".env")
  if err := viper.ReadInConfig(); err != nil {
      log.Println("No .env file found, using system env variables")
  }
    
  viper.AutomaticEnv()
	viper.AutomaticEnv()

	rpcURL := viper.GetString("ETH_RPC_URL")
	port := viper.GetString("PORT")

	gasOracle := eth.NewGasOracle(5)
	observer, err := eth.NewObserver(rpcURL, gasOracle)
	if err != nil {
		log.Fatalf("Ethereum connection error: %v", err)
	}

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "OK")
	})

	http.HandleFunc("/gas", func(w http.ResponseWriter, r *http.Request) {
		avg := gasOracle.GetAverage()
		fmt.Fprintf(w, "{\"average_gas_wei\": \"%s\"}", avg.String())
	})

	server := &http.Server{Addr: ":" + port}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("GHOst API listening on port %s", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server error: %v", err)
		}
	}()

	go func() {
		log.Println("GHOst: Observer starting. Monitoring blocks...")
		if err := observer.WatchBlocks(ctx); err != nil {
			log.Printf("Error in block stream: %v", err)
			stop()
		}
	}()

	<-ctx.Done()
	log.Println("GHOst: Shutting down gracefully...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("Error during HTTP shutdown: %v", err)
	}

	log.Println("GHOst: Service stopped.")
}