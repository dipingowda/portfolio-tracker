package models

import "time"

type Holding struct {
	UserID   string    `bson:"user_id" json:"userId"`
	Symbol   string    `bson:"symbol" json:"symbol"`
	Quantity int       `bson:"quantity" json:"quantity"`
	BuyPrice float64   `bson:"buy_price" json:"buyPrice"`
	BuyDate  time.Time `bson:"buy_date" json:"buyDate"`
}

type PortfolioView struct {
	UserID      string    `json:"userId"`
	Holdings    []Holding `json:"holdings"`
	TotalCost   float64   `json:"totalCost"`
	TotalValue  float64   `json:"totalValue"`
	TotalPnL    float64   `json:"totalPnL"`
	TotalPnLPct float64   `json:"totalPnLPct"`
}

type HoldingView struct {
	Symbol    string  `json:"symbol"`
	Quantity  int     `json:"quantity"`
	BuyPrice  float64 `json:"buyPrice"`
	LastPrice float64 `json:"lastPrice"`
	Value     float64 `json:"value"`
	PnL       float64 `json:"pnl"`
	PnLPct    float64 `json:"pnlPct"`
}
