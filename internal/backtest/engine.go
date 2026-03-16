package backtest

import (
	"AIWorkHelper/internal/model"
	"context"
	"fmt"
	"math"
)

type StrategyType string

const (
	StrategyTypeFixedSLTP       StrategyType = "fixed_sl_tp"
	StrategyTypeTrailingStop    StrategyType = "trailing_stop"
	StrategyTypeMultiWalletCopy StrategyType = "multi_wallet_copy"
)

type ExitReason string

const (
	ExitReasonTakeProfit   ExitReason = "take_profit"
	ExitReasonStopLoss     ExitReason = "stop_loss"
	ExitReasonTrailingStop ExitReason = "trailing_stop"
	ExitReasonTimeout      ExitReason = "timeout"
	ExitReasonManual       ExitReason = "manual"
)

type PositionSizeType string

const (
	PositionSizeTypeFixedAmount PositionSizeType = "fixed_amount"
	PositionSizeTypePercent     PositionSizeType = "percent"
	PositionSizeTypeFixedToken  PositionSizeType = "fixed_token"
)

type Engine struct {
	priceModel  model.PriceDataModel
	signalModel model.SignalModel
	tradeModel  model.TradeModel
}

func NewEngine(priceModel model.PriceDataModel, signalModel model.SignalModel, tradeModel model.TradeModel) *Engine {
	return &Engine{
		priceModel:  priceModel,
		signalModel: signalModel,
		tradeModel:  tradeModel,
	}
}

type BacktestRequest struct {
	Signals        []*model.Signal
	Config         *model.BacktestConfig
	InitialCapital float64
}

type TradeSimulation struct {
	SignalID          string
	TokenAddress      string
	EntryPrice        float64
	ExitPrice         float64
	HighestPrice      float64
	PositionSize      float64
	TokenAmount       float64
	EntryTime         int64
	ExitTime          int64
	HoldDuration      float64
	Pnl               float64
	PnlPercent        float64
	ExitReason        ExitReason
	TrailingStopPrice float64
	IsWin             bool
}

type BacktestSummary struct {
	TotalSignals   int
	ExecutedTrades int
	WinCount       int
	LossCount      int
	WinRate        float64
	TotalReturn    float64
	MaxDrawdown    float64
	SharpeRatio    float64
	AvgWin         float64
	AvgLoss        float64
	ProfitFactor   float64
	AvgHoldTime    float64
	FinalCapital   float64
	PeakCapital    float64
	Trades         []*TradeSimulation
	DailyReturns   []float64
}

func (e *Engine) RunBacktest(ctx context.Context, req *BacktestRequest) (*BacktestSummary, error) {
	if len(req.Signals) == 0 {
		return nil, fmt.Errorf("no signals provided")
	}

	summary := &BacktestSummary{
		TotalSignals: len(req.Signals),
		Trades:       make([]*TradeSimulation, 0),
		DailyReturns: make([]float64, 0),
		PeakCapital:  req.InitialCapital,
		FinalCapital: req.InitialCapital,
	}

	for _, signal := range req.Signals {
		trade, err := e.simulateTrade(ctx, signal, req.Config, summary.FinalCapital)
		if err != nil {
			continue
		}

		if trade != nil {
			summary.Trades = append(summary.Trades, trade)
			summary.ExecutedTrades++
			summary.FinalCapital += trade.Pnl

			if trade.Pnl > 0 {
				summary.WinCount++
			} else {
				summary.LossCount++
			}

			if summary.FinalCapital > summary.PeakCapital {
				summary.PeakCapital = summary.FinalCapital
			}

			drawdown := (summary.PeakCapital - summary.FinalCapital) / summary.PeakCapital * 100
			if drawdown > summary.MaxDrawdown {
				summary.MaxDrawdown = drawdown
			}
		}
	}

	e.calculateMetrics(summary, req.InitialCapital)

	return summary, nil
}

func (e *Engine) simulateTrade(ctx context.Context, signal *model.Signal, config *model.BacktestConfig, currentCapital float64) (*TradeSimulation, error) {
	prices, err := e.priceModel.FindByTokenAndTimeRange(ctx, signal.TokenAddress, signal.Timestamp, signal.Timestamp+config.MaxHoldTime)
	if err != nil {
		return nil, err
	}

	if len(prices) == 0 {
		return nil, fmt.Errorf("no price data available")
	}

	entryPrice := prices[0].Price
	if entryPrice <= 0 {
		entryPrice = signal.PriceEntry
	}

	positionSize := e.calculatePositionSize(config, currentCapital, entryPrice)
	if positionSize <= 0 {
		return nil, fmt.Errorf("invalid position size")
	}

	trade := &TradeSimulation{
		SignalID:     signal.ID,
		TokenAddress: signal.TokenAddress,
		EntryPrice:   entryPrice,
		HighestPrice: entryPrice,
		PositionSize: positionSize,
		TokenAmount:  positionSize / entryPrice,
		EntryTime:    prices[0].Timestamp,
	}

	takeProfitPrice := entryPrice * (1 + config.TakeProfitPercent/100)
	stopLossPrice := entryPrice * (1 - config.StopLossPercent/100)
	trailingActivated := false
	trailingStopPrice := entryPrice

	for i, price := range prices {
		if price.Price > trade.HighestPrice {
			trade.HighestPrice = price.Price
		}

		if config.StrategyType == string(StrategyTypeTrailingStop) {
			if trade.HighestPrice >= entryPrice*(1+config.TrailingActivationPercent/100) {
				trailingActivated = true
				trailingStopPrice = trade.HighestPrice * (1 - config.TrailingStopPercent/100)
				trade.TrailingStopPrice = trailingStopPrice
			}
		}

		if i > 0 && price.Price >= takeProfitPrice {
			trade.ExitPrice = price.Price
			trade.ExitTime = price.Timestamp
			trade.ExitReason = ExitReasonTakeProfit
			break
		}

		if price.Price <= stopLossPrice {
			trade.ExitPrice = price.Price
			trade.ExitTime = price.Timestamp
			trade.ExitReason = ExitReasonStopLoss
			break
		}

		if config.StrategyType == string(StrategyTypeTrailingStop) && trailingActivated && price.Price <= trailingStopPrice {
			trade.ExitPrice = price.Price
			trade.ExitTime = price.Timestamp
			trade.ExitReason = ExitReasonTrailingStop
			break
		}

		if i == len(prices)-1 || price.Timestamp >= signal.Timestamp+config.MaxHoldTime {
			trade.ExitPrice = price.Price
			trade.ExitTime = price.Timestamp
			trade.ExitReason = ExitReasonTimeout
			break
		}
	}

	trade.HoldDuration = float64(trade.ExitTime-trade.EntryTime) / 3600
	trade.Pnl = (trade.ExitPrice - trade.EntryPrice) * trade.TokenAmount
	trade.PnlPercent = (trade.ExitPrice - trade.EntryPrice) / trade.EntryPrice * 100
	trade.IsWin = trade.Pnl > 0

	return trade, nil
}

func (e *Engine) calculatePositionSize(config *model.BacktestConfig, currentCapital, entryPrice float64) float64 {
	switch config.PositionSizeType {
	case string(PositionSizeTypeFixedAmount):
		return config.PositionSizeValue
	case string(PositionSizeTypePercent):
		return currentCapital * config.PositionSizeValue / 100
	case string(PositionSizeTypeFixedToken):
		return config.PositionSizeValue * entryPrice
	default:
		return currentCapital * 0.1
	}
}

func (e *Engine) calculateMetrics(summary *BacktestSummary, initialCapital float64) {
	if summary.ExecutedTrades == 0 {
		return
	}

	summary.WinRate = float64(summary.WinCount) / float64(summary.ExecutedTrades) * 100
	summary.TotalReturn = (summary.FinalCapital - initialCapital) / initialCapital * 100

	var totalWin, totalLoss float64
	var totalHoldTime float64

	for _, trade := range summary.Trades {
		totalHoldTime += trade.HoldDuration
		if trade.Pnl > 0 {
			totalWin += trade.Pnl
		} else {
			totalLoss += math.Abs(trade.Pnl)
		}
	}

	if summary.WinCount > 0 {
		summary.AvgWin = totalWin / float64(summary.WinCount)
	}
	if summary.LossCount > 0 {
		summary.AvgLoss = totalLoss / float64(summary.LossCount)
	}
	if totalLoss > 0 {
		summary.ProfitFactor = totalWin / totalLoss
	}
	summary.AvgHoldTime = totalHoldTime / float64(summary.ExecutedTrades)

	if len(summary.DailyReturns) > 1 {
		mean := 0.0
		for _, r := range summary.DailyReturns {
			mean += r
		}
		mean /= float64(len(summary.DailyReturns))

		variance := 0.0
		for _, r := range summary.DailyReturns {
			variance += math.Pow(r-mean, 2)
		}
		variance /= float64(len(summary.DailyReturns))
		stdDev := math.Sqrt(variance)

		if stdDev > 0 {
			summary.SharpeRatio = (mean * 365) / (stdDev * math.Sqrt(365))
		}
	}
}

func (e *Engine) RunMultiWalletBacktest(ctx context.Context, req *BacktestRequest, wallets []*model.Wallet) (*BacktestSummary, error) {
	if len(wallets) == 0 {
		return e.RunBacktest(ctx, req)
	}

	allTrades := make([]*TradeSimulation, 0)
	var totalCapital, finalCapital, peakCapital float64 = req.InitialCapital, req.InitialCapital, req.InitialCapital

	for _, wallet := range wallets {
		walletSignals := e.filterSignalsByWallet(req.Signals, wallet.ID)
		if len(walletSignals) == 0 {
			continue
		}

		walletReq := &BacktestRequest{
			Signals:        walletSignals,
			Config:         req.Config,
			InitialCapital: req.InitialCapital / float64(len(wallets)),
		}

		summary, err := e.RunBacktest(ctx, walletReq)
		if err != nil {
			continue
		}

		allTrades = append(allTrades, summary.Trades...)
		finalCapital += summary.TotalReturn * req.InitialCapital / 100 / float64(len(wallets))

		if finalCapital > peakCapital {
			peakCapital = finalCapital
		}
	}

	result := &BacktestSummary{
		TotalSignals:   len(req.Signals),
		ExecutedTrades: len(allTrades),
		Trades:         allTrades,
		FinalCapital:   finalCapital,
		PeakCapital:    peakCapital,
	}

	e.calculateMetrics(result, totalCapital)

	return result, nil
}

func (e *Engine) filterSignalsByWallet(signals []*model.Signal, walletID string) []*model.Signal {
	var filtered []*model.Signal
	for _, s := range signals {
		for _, wid := range s.WalletIDs {
			if wid == walletID {
				filtered = append(filtered, s)
				break
			}
		}
	}
	return filtered
}
