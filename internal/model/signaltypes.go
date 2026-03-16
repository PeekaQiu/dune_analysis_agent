package model

import (
	"time"
)

type SignalStatus int

const (
	SignalStatusPending SignalStatus = iota
	SignalStatusActive
	SignalStatusClosed
	SignalStatusLiquidated
)

type SignalType int

const (
	SignalTypeTokenLaunch SignalType = iota
	SignalTypeSmartMoney
	SignalTypeKOLCall
)

type Signal struct {
	ID           string                 `bson:"_id,omitempty" json:"id"`
	TokenAddress string                 `bson:"token_address" json:"tokenAddress"`
	TokenSymbol  string                 `bson:"token_symbol" json:"tokenSymbol"`
	Chain        string                 `bson:"chain" json:"chain"`
	Source       string                 `bson:"source" json:"source"`
	SignalType   SignalType             `bson:"signal_type" json:"signalType"`
	PriceEntry   float64                `bson:"price_entry" json:"priceEntry"`
	PricePeak    float64                `bson:"price_peak" json:"pricePeak"`
	PriceLow     float64                `bson:"price_low" json:"priceLow"`
	PriceCurrent float64                `bson:"price_current" json:"priceCurrent"`
	Timestamp    int64                  `bson:"timestamp" json:"timestamp"`
	Status       SignalStatus           `bson:"status" json:"status"`
	KOLIDs       []string               `bson:"kol_ids" json:"kolIds"`
	WalletIDs    []string               `bson:"wallet_ids" json:"walletIds"`
	Metadata     map[string]interface{} `bson:"metadata" json:"metadata"`
	CreateAt     time.Time              `bson:"create_at" json:"createAt"`
	UpdateAt     time.Time              `bson:"update_at" json:"updateAt"`
}

type KOL struct {
	ID           string    `bson:"_id,omitempty" json:"id"`
	Handle       string    `bson:"handle" json:"handle"`
	Platform     string    `bson:"platform" json:"platform"`
	Followers    int64     `bson:"followers" json:"followers"`
	SuccessRate  float64   `bson:"success_rate" json:"successRate"`
	AvgReturn    float64   `bson:"avg_return" json:"avgReturn"`
	TotalSignals int       `bson:"total_signals" json:"totalSignals"`
	WinCount     int       `bson:"win_count" json:"winCount"`
	LossCount    int       `bson:"loss_count" json:"lossCount"`
	Embedding    []float32 `bson:"embedding" json:"embedding"`
	Tags         []string  `bson:"tags" json:"tags"`
	CreateAt     time.Time `bson:"create_at" json:"createAt"`
	UpdateAt     time.Time `bson:"update_at" json:"updateAt"`
}

type Wallet struct {
	ID             string    `bson:"_id,omitempty" json:"id"`
	Address        string    `bson:"address" json:"address"`
	Chain          string    `bson:"chain" json:"chain"`
	Type           string    `bson:"type" json:"type"`
	TotalProfit    float64   `bson:"total_profit" json:"totalProfit"`
	TotalLoss      float64   `bson:"total_loss" json:"totalLoss"`
	WinRate        float64   `bson:"win_rate" json:"winRate"`
	AvgHoldTime    float64   `bson:"avg_hold_time" json:"avgHoldTime"`
	TradesCount    int       `bson:"trades_count" json:"tradesCount"`
	SuccessTrades  int       `bson:"success_trades" json:"successTrades"`
	FailedTrades   int       `bson:"failed_trades" json:"failedTrades"`
	Embedding      []float32 `bson:"embedding" json:"embedding"`
	Tags           []string  `bson:"tags" json:"tags"`
	LastActiveTime int64     `bson:"last_active_time" json:"lastActiveTime"`
	CreateAt       time.Time `bson:"create_at" json:"createAt"`
	UpdateAt       time.Time `bson:"update_at" json:"updateAt"`
}

type Trade struct {
	ID           string    `bson:"_id,omitempty" json:"id"`
	WalletID     string    `bson:"wallet_id" json:"walletId"`
	SignalID     string    `bson:"signal_id" json:"signalId"`
	TokenAddress string    `bson:"token_address" json:"tokenAddress"`
	Type         string    `bson:"type" json:"type"`
	EntryPrice   float64   `bson:"entry_price" json:"entryPrice"`
	ExitPrice    float64   `bson:"exit_price" json:"exitPrice"`
	Amount       float64   `bson:"amount" json:"amount"`
	Pnl          float64   `bson:"pnl" json:"pnl"`
	PnlPercent   float64   `bson:"pnl_percent" json:"pnlPercent"`
	EntryTime    int64     `bson:"entry_time" json:"entryTime"`
	ExitTime     int64     `bson:"exit_time" json:"exitTime"`
	HoldDuration float64   `bson:"hold_duration" json:"holdDuration"`
	Status       string    `bson:"status" json:"status"`
	CreateAt     time.Time `bson:"create_at" json:"createAt"`
}

type BacktestConfig struct {
	ID                        string                 `bson:"_id,omitempty" json:"id"`
	Name                      string                 `bson:"name" json:"name"`
	StrategyType              string                 `bson:"strategy_type" json:"strategyType"`
	StopLossPercent           float64                `bson:"stop_loss_percent" json:"stopLossPercent"`
	TakeProfitPercent         float64                `bson:"take_profit_percent" json:"takeProfitPercent"`
	TrailingStopPercent       float64                `bson:"trailing_stop_percent" json:"trailingStopPercent"`
	TrailingActivationPercent float64                `bson:"trailing_activation_percent" json:"trailingActivationPercent"`
	MaxHoldTime               int64                  `bson:"max_hold_time" json:"maxHoldTime"`
	PositionSizeType          string                 `bson:"position_size_type" json:"positionSizeType"`
	PositionSizeValue         float64                `bson:"position_size_value" json:"positionSizeValue"`
	WalletIDs                 []string               `bson:"wallet_ids" json:"walletIds"`
	SignalFilters             map[string]interface{} `bson:"signal_filters" json:"signalFilters"`
	CreateAt                  time.Time              `bson:"create_at" json:"createAt"`
}

type BacktestResult struct {
	ID             string        `bson:"_id,omitempty" json:"id"`
	ConfigID       string        `bson:"config_id" json:"configId"`
	TotalSignals   int           `bson:"total_signals" json:"totalSignals"`
	ExecutedTrades int           `bson:"executed_trades" json:"executedTrades"`
	WinCount       int           `bson:"win_count" json:"winCount"`
	LossCount      int           `bson:"loss_count" json:"lossCount"`
	WinRate        float64       `bson:"win_rate" json:"winRate"`
	TotalReturn    float64       `bson:"total_return" json:"totalReturn"`
	MaxDrawdown    float64       `bson:"max_drawdown" json:"maxDrawdown"`
	SharpeRatio    float64       `bson:"sharpe_ratio" json:"sharpeRatio"`
	AvgWin         float64       `bson:"avg_win" json:"avgWin"`
	AvgLoss        float64       `bson:"avg_loss" json:"avgLoss"`
	ProfitFactor   float64       `bson:"profit_factor" json:"profitFactor"`
	AvgHoldTime    float64       `bson:"avg_hold_time" json:"avgHoldTime"`
	Trades         []TradeResult `bson:"trades" json:"trades"`
	StartTime      int64         `bson:"start_time" json:"startTime"`
	EndTime        int64         `bson:"end_time" json:"endTime"`
	CreateAt       time.Time     `bson:"create_at" json:"createAt"`
}

type TradeResult struct {
	SignalID     string  `bson:"signal_id" json:"signalId"`
	TokenAddress string  `bson:"token_address" json:"tokenAddress"`
	EntryPrice   float64 `bson:"entry_price" json:"entryPrice"`
	ExitPrice    float64 `bson:"exit_price" json:"exitPrice"`
	Pnl          float64 `bson:"pnl" json:"pnl"`
	PnlPercent   float64 `bson:"pnl_percent" json:"pnlPercent"`
	HoldDuration float64 `bson:"hold_duration" json:"holdDuration"`
	ExitReason   string  `bson:"exit_reason" json:"exitReason"`
}

type PriceData struct {
	ID           string    `bson:"_id,omitempty" json:"id"`
	TokenAddress string    `bson:"token_address" json:"tokenAddress"`
	Chain        string    `bson:"chain" json:"chain"`
	Price        float64   `bson:"price" json:"price"`
	Volume24h    float64   `bson:"volume_24h" json:"volume24h"`
	Liquidity    float64   `bson:"liquidity" json:"liquidity"`
	Timestamp    int64     `bson:"timestamp" json:"timestamp"`
	Source       string    `bson:"source" json:"source"`
	CreateAt     time.Time `bson:"create_at" json:"createAt"`
}

type SignalKOLRelation struct {
	ID         string    `bson:"_id,omitempty" json:"id"`
	SignalID   string    `bson:"signal_id" json:"signalId"`
	KOLID      string    `bson:"kol_id" json:"kolId"`
	Confidence float64   `bson:"confidence" json:"confidence"`
	CreateAt   time.Time `bson:"create_at" json:"createAt"`
}

type KOLPerformance struct {
	ID          string    `bson:"_id,omitempty" json:"id"`
	KOLID       string    `bson:"kol_id" json:"kolId"`
	Period      string    `bson:"period" json:"period"`
	SignalCount int       `bson:"signal_count" json:"signalCount"`
	WinCount    int       `bson:"win_count" json:"winCount"`
	LossCount   int       `bson:"loss_count" json:"lossCount"`
	TotalReturn float64   `bson:"total_return" json:"totalReturn"`
	AvgReturn   float64   `bson:"avg_return" json:"avgReturn"`
	MaxReturn   float64   `bson:"max_return" json:"maxReturn"`
	MinReturn   float64   `bson:"min_return" json:"minReturn"`
	CreateAt    time.Time `bson:"create_at" json:"createAt"`
}
