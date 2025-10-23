package output

import (
	"encoding/json"

	"github.com/auction-simulator/auction-simulator/internal/simulator"
)

func FormatAuctionJSON(result *simulator.AuctionResult) ([]byte, error) {
	bids := make([]map[string]interface{}, len(result.Bids))
	for i, bid := range result.Bids {
		bids[i] = map[string]interface{}{
			"bidder_id": bid.BidderID,
			"amount":    bid.Amount,
			"time":      bid.Time.Format("2006-01-02T15:04:05.000Z07:00"),
		}
	}

	var winner map[string]interface{}
	if result.Winner != nil {
		winner = map[string]interface{}{
			"bidder_id": result.Winner.BidderID,
			"amount":    result.Winner.Amount,
		}
	}

	data := map[string]interface{}{
		"id":         result.AuctionID,
		"attributes": result.Attributes,
		"bids":       bids,
		"winner":     winner,
		"duration":   result.Duration.String(),
		"bid_count":  len(result.Bids),
	}

	return json.MarshalIndent(data, "", "  ")
}
