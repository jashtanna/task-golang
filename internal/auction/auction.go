package auction

import (
	"sync"
	"time"
)

type Attributes map[string]interface{}

type Auction struct {
	ID         string
	Attributes Attributes
	Timeout    time.Duration
	StartTime  time.Time
	EndTime    time.Time
}

type Bid struct {
	BidderID string
	Amount   float64
	Time     time.Time
}

type Winner struct {
	BidderID string
	Amount   float64
}

func NewAuction(id string, attributes Attributes, timeout time.Duration) *Auction {
	return &Auction{
		ID:         id,
		Attributes: attributes,
		Timeout:    timeout,
		StartTime:  time.Now(),
	}
}

type AuctionEngine struct {
	bids    []*Bid
	mu      sync.RWMutex
	done    chan struct{}
	endTime time.Time
}

func NewAuctionEngine() *AuctionEngine {
	return &AuctionEngine{
		bids: make([]*Bid, 0),
		done: make(chan struct{}),
	}
}

func (ae *AuctionEngine) SubmitBid(bid *Bid) bool {
	ae.mu.Lock()
	defer ae.mu.Unlock()

	select {
	case <-ae.done:
		return false
	default:
		ae.bids = append(ae.bids, bid)
		return true
	}
}

func (ae *AuctionEngine) Close() ([]*Bid, *Winner) {
	close(ae.done)

	ae.mu.Lock()
	ae.endTime = time.Now()
	ae.mu.Unlock()

	ae.mu.RLock()
	defer ae.mu.RUnlock()

	if len(ae.bids) == 0 {
		return ae.bids, nil
	}

	winner := ae.findWinner()
	return ae.bids, winner
}

func (ae *AuctionEngine) EndTime() time.Time {
	ae.mu.RLock()
	defer ae.mu.RUnlock()
	return ae.endTime
}

func (ae *AuctionEngine) findWinner() *Winner {
	var maxBid *Bid
	for _, bid := range ae.bids {
		if maxBid == nil || bid.Amount > maxBid.Amount {
			maxBid = bid
		}
	}
	if maxBid == nil {
		return nil
	}
	return &Winner{BidderID: maxBid.BidderID, Amount: maxBid.Amount}
}
