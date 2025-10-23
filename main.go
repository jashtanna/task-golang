package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/auction-simulator/auction-simulator/internal/output"
	"github.com/auction-simulator/auction-simulator/internal/simulator"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Fatal error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	outputDir := "output"
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	fmt.Printf("System Resources: vCPU=%d\n", runtime.NumCPU())

	startTime := time.Now()

	sim := simulator.NewAuctionSimulator(40, 100, 30*time.Second)
	results := sim.Run()

	endTime := time.Now()
	totalDuration := endTime.Sub(startTime)

	fmt.Printf("\n=== AUCTION RESULTS ===\n")
	fmt.Printf("Total Execution Time: %v\n", totalDuration)
	fmt.Printf("Total Auctions: %d\n", len(results))

	if err := saveResults(outputDir, results); err != nil {
		return fmt.Errorf("failed to save results: %w", err)
	}

	printSummary(results)
	return nil
}

func saveResults(outputDir string, results []*simulator.AuctionResult) error {
	for _, result := range results {
		filename := filepath.Join(outputDir, fmt.Sprintf("auction_%s.json", result.AuctionID))
		data, err := output.FormatAuctionJSON(result)
		if err != nil {
			return fmt.Errorf("failed to format auction %s: %w", result.AuctionID, err)
		}
		if err := os.WriteFile(filename, data, 0644); err != nil {
			return fmt.Errorf("failed to write file %s: %w", filename, err)
		}
	}
	return nil
}

func printSummary(results []*simulator.AuctionResult) {
	var totalBids, totalWinners int

	for _, result := range results {
		totalBids += len(result.Bids)
		if result.Winner != nil {
			totalWinners++
		}
	}

	fmt.Printf("\nTotal Bids Received: %d\n", totalBids)
	fmt.Printf("Auctions with Winners: %d\n", totalWinners)
	fmt.Printf("Average Bids per Auction: %.2f\n", float64(totalBids)/float64(len(results)))
}
