package services

import (
	"context"
	"errors"
	"math"
	"sync"
	"time"

	"github.com/dipingowda/portfolio-tracker/internal/models"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type PortfolioService struct {
	col *mongo.Collection
}

func NewPortfolioService(db *mongo.Database) *PortfolioService {
	c := db.Collection("positions")
	// index: userId+symbol recommended (create in init if you want)
	return &PortfolioService{col: c}
}

// Upsert a holding (add or update)
func (s *PortfolioService) UpsertHolding(ctx context.Context, h models.Holding) error {
	if h.UserID == "" || h.Symbol == "" {
		return errors.New("missing userId or symbol")
	}
	h.AddedAt = time.Now()
	_, err := s.col.UpdateOne(ctx,
		bson.M{"userId": h.UserID, "symbol": h.Symbol},
		bson.M{"$set": h},
		optionsUpsert())
	return err
}

func optionsUpsert() options.Lister[options.UpdateOneOptions] {
	up := true
	return options.UpdateOne().SetUpsert(up)
}

// Get holdings
func (s *PortfolioService) ListHoldings(ctx context.Context, userID string) ([]models.Holding, error) {
	cur, err := s.col.Find(ctx, bson.M{"userId": userID})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var res []models.Holding
	for cur.Next(ctx) {
		var h models.Holding
		if err := cur.Decode(&h); err != nil {
			return nil, err
		}
		res = append(res, h)
	}
	return res, cur.Err()
}

// --------- Price fetch (dummy now, replace with real API later) ----------
type PriceFetcher interface {
	Price(ctx context.Context, symbol string) (float64, error)
}

type DummyFetcher struct{}

func (d DummyFetcher) Price(ctx context.Context, symbol string) (float64, error) {
	seed := float64(len(symbol))
	return 50.0 + math.Mod(seed*7, 150), nil
}

// Concurrently compute portfolio view
func (s *PortfolioService) PortfolioView(ctx context.Context, userID string, fetcher PriceFetcher) (models.PortfolioView, error) {
	holds, err := s.ListHoldings(ctx, userID)
	if err != nil {
		return models.PortfolioView{}, err
	}

	type result struct {
		idx int
		p   float64
		err error
	}

	out := make([]models.HoldingView, len(holds))
	ch := make(chan result, len(holds))

	workers := intMax(4, intMin(16, len(holds)))
	sem := make(chan struct{}, workers)

	for i, h := range holds {
		i, h := i, h
		sem <- struct{}{}
		go func() {
			defer func() { <-sem }()
			p, e := fetcher.Price(ctx, h.Symbol)
			ch <- result{idx: i, p: p, err: e}
		}()
	}

	for k := 0; k < len(holds); k++ {
		r := <-ch
		h := holds[r.idx]
		lp := 0.0
		if r.err == nil {
			lp = r.p
		}
		val := lp * h.Quantity
		cost := h.BuyPrice * h.Quantity
		pnl := val - cost
		pnlPct := 0.0
		if cost > 0 {
			pnlPct = (pnl / cost) * 100
		}

		out[r.idx] = models.HoldingView{
			Symbol:    h.Symbol,
			Quantity:  h.Quantity,
			BuyPrice:  h.BuyPrice,
			LastPrice: lp,
			Value:     val,
			PnL:       pnl,
			PnLPct:    pnlPct,
		}
	}

	var totalCost, totalVal float64
	for _, v := range out {
		totalVal += v.Value
		totalCost += v.BuyPrice * v.Quantity
	}
	totalPnL := totalVal - totalCost
	totalPnLPct := 0.0
	if totalCost > 0 {
		totalPnLPct = (totalPnL / totalCost) * 100
	}

	return models.PortfolioView{
		UserID:      userID,
		Holdings:    out,
		TotalCost:   totalCost,
		TotalValue:  totalVal,
		TotalPnL:    totalPnL,
		TotalPnLPct: totalPnLPct,
	}, nil
}

func intMin(a, b int) int {
	if a < b {
		return a
	}
	return b
}
func intMax(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// Example hook to schedule refresh jobs later (if you want cron-like):
func (s *PortfolioService) ScheduledRefresh(ctx context.Context, fetcher PriceFetcher, tick time.Duration, users []string) {
	wg := sync.WaitGroup{}
	for range time.Tick(tick) {
		for _, u := range users {
			u := u
			wg.Add(1)
			go func() {
				defer wg.Done()
				_, _ = s.PortfolioView(ctx, u, fetcher)
			}()
		}
		wg.Wait()
	}
}
