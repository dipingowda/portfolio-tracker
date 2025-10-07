package models

import "time"

type Holding struct {
	UserID   string    `bson:"userId" json:"userId"`
	Symbol   string    `bson:"symbol" json:"symbol"`
	Quantity float64   `bson:"quantity" json:"quantity"`
	BuyPrice float64   `bson:"buyPrice" json:"buyPrice"`
	AddedAt  time.Time `bson:"addedAt" json:"addedAt"`
}

type PortfolioView struct {
	UserID      string        `json:"userId"`
	Holdings    []HoldingView `json:"holdings"`
	TotalCost   float64       `json:"totalCost"`
	TotalValue  float64       `json:"totalValue"`
	TotalPnL    float64       `json:"totalPnL"`
	TotalPnLPct float64       `json:"totalPnLPct"`
}

type HoldingView struct {
	Symbol    string  `json:"symbol"`
	Quantity  float64 `json:"quantity"`
	BuyPrice  float64 `json:"buyPrice"`
	LastPrice float64 `json:"lastPrice"`
	Value     float64 `json:"value"`
	PnL       float64 `json:"pnl"`
	PnLPct    float64 `json:"pnlPct"`
}
