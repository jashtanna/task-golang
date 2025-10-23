package simulator

import (
	"fmt"
	"math/rand"
	"sync"
	"time"

	"github.com/auction-simulator/auction-simulator/internal/auction"
)

type AuctionResult struct {
	AuctionID  string
	Attributes auction.Attributes
	Bids       []*auction.Bid
	Winner     *auction.Winner
	Duration   time.Duration
}

type AuctionSimulator struct {
	numAuctions    int
	numBidders     int
	auctionTimeout time.Duration
}

func NewAuctionSimulator(numAuctions, numBidders int, timeout time.Duration) *AuctionSimulator {
	return &AuctionSimulator{
		numAuctions:    numAuctions,
		numBidders:     numBidders,
		auctionTimeout: timeout,
	}
}

func (as *AuctionSimulator) Run() []*AuctionResult {
	results := make([]*AuctionResult, 0, as.numAuctions)
	resultsCh := make(chan *AuctionResult, as.numAuctions)
	var wg sync.WaitGroup

	for i := 0; i < as.numAuctions; i++ {
		wg.Add(1)
		go func(auctionID int) {
			defer wg.Done()
			result := as.runAuction(auctionID)
			resultsCh <- result
		}(i)
	}

	go func() {
		wg.Wait()
		close(resultsCh)
	}()

	for result := range resultsCh {
		results = append(results, result)
	}

	return results
}

func (as *AuctionSimulator) runAuction(auctionID int) *AuctionResult {
	id := fmt.Sprintf("auction_%03d", auctionID)
	attrs := generateAttributes()
	auc := auction.NewAuction(id, attrs, as.auctionTimeout)
	engine := auction.NewAuctionEngine()

	var wg sync.WaitGroup
	bidCh := make(chan *auction.Bid)

	for i := 0; i < as.numBidders; i++ {
		wg.Add(1)
		go func(bidderID int) {
			defer wg.Done()
			if bid := as.generateBid(bidderID); bid != nil {
				bidCh <- bid
			}
		}(i)
	}

	go func() {
		wg.Wait()
		close(bidCh)
	}()

	timer := time.NewTimer(as.auctionTimeout)
	defer timer.Stop()

	for {
		select {
		case bid, ok := <-bidCh:
			if !ok {
				bids, winner := engine.Close()
				return &AuctionResult{
					AuctionID:  id,
					Attributes: attrs,
					Bids:       bids,
					Winner:     winner,
					Duration:   engine.EndTime().Sub(auc.StartTime),
				}
			}
			engine.SubmitBid(bid)
		case <-timer.C:
			bids, winner := engine.Close()
			return &AuctionResult{
				AuctionID:  id,
				Attributes: attrs,
				Bids:       bids,
				Winner:     winner,
				Duration:   engine.EndTime().Sub(auc.StartTime),
			}
		}
	}
}

func (as *AuctionSimulator) generateBid(bidderID int) *auction.Bid {
	if rand.Float64() < 0.75 {
		return &auction.Bid{
			BidderID: fmt.Sprintf("bidder_%03d", bidderID),
			Amount:   rand.Float64()*10000 + 100,
			Time:     time.Now(),
		}
	}
	return nil
}

func generateAttributes() auction.Attributes {
	attrs := make(auction.Attributes)
	categories := []string{"condition", "age", "color", "size", "material", "rarity", "origin", "authenticity", "completeness", "provenance",
		"craftsmanship", "demand", "market_trend", "historical_value", "scarcity", "brand", "edition", "weight", "dimensions", "certification"}

	values := []interface{}{"excellent", "good", "fair", "rare", "new", "vintage", "modern", "premium", "standard", "unique"}

	for i, cat := range categories {
		attrs[cat] = values[i%len(values)]
	}
	return attrs
}
