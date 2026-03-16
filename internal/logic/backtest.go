package logic

import (
	"AIWorkHelper/internal/backtest"
	"AIWorkHelper/internal/model"
	"AIWorkHelper/internal/svc"
	"context"
	"fmt"
	"time"
)

type BacktestLogic struct {
	svcCtx *svc.ServiceContext
	engine *backtest.Engine
}

func NewBacktestLogic(svcCtx *svc.ServiceContext) *BacktestLogic {
	engine := backtest.NewEngine(svcCtx.PriceDataModel, svcCtx.SignalModel, svcCtx.TradeModel)
	return &BacktestLogic{
		svcCtx: svcCtx,
		engine: engine,
	}
}

type CreateBacktestConfigReq struct {
	Name                      string                 `json:"name"`
	StrategyType              string                 `json:"strategyType"`
	StopLossPercent           float64                `json:"stopLossPercent"`
	TakeProfitPercent         float64                `json:"takeProfitPercent"`
	TrailingStopPercent       float64                `json:"trailingStopPercent"`
	TrailingActivationPercent float64                `json:"trailingActivationPercent"`
	MaxHoldTime               int64                  `json:"maxHoldTime"`
	PositionSizeType          string                 `json:"positionSizeType"`
	PositionSizeValue         float64                `json:"positionSizeValue"`
	WalletIDs                 []string               `json:"walletIds"`
	SignalFilters             map[string]interface{} `json:"signalFilters"`
}

type BacktestConfigResp struct {
	ID                        string                 `json:"id"`
	Name                      string                 `json:"name"`
	StrategyType              string                 `json:"strategyType"`
	StopLossPercent           float64                `json:"stopLossPercent"`
	TakeProfitPercent         float64                `json:"takeProfitPercent"`
	TrailingStopPercent       float64                `json:"trailingStopPercent"`
	TrailingActivationPercent float64                `json:"trailingActivationPercent"`
	MaxHoldTime               int64                  `json:"maxHoldTime"`
	PositionSizeType          string                 `json:"positionSizeType"`
	PositionSizeValue         float64                `json:"positionSizeValue"`
	WalletIDs                 []string               `json:"walletIds"`
	SignalFilters             map[string]interface{} `json:"signalFilters"`
	CreateAt                  time.Time              `json:"createAt"`
}

type RunBacktestReq struct {
	ConfigID       string   `json:"configId" binding:"required"`
	StartTime      int64    `json:"startTime"`
	EndTime        int64    `json:"endTime"`
	InitialCapital float64  `json:"initialCapital"`
	WalletIDs      []string `json:"walletIds"`
}

type BacktestTradeResp struct {
	SignalID     string  `json:"signalId"`
	TokenAddress string  `json:"tokenAddress"`
	EntryPrice   float64 `json:"entryPrice"`
	ExitPrice    float64 `json:"exitPrice"`
	Pnl          float64 `json:"pnl"`
	PnlPercent   float64 `json:"pnlPercent"`
	HoldDuration float64 `json:"holdDuration"`
	ExitReason   string  `json:"exitReason"`
}

type BacktestResultResp struct {
	ID             string              `json:"id"`
	ConfigID       string              `json:"configId"`
	TotalSignals   int                 `json:"totalSignals"`
	ExecutedTrades int                 `json:"executedTrades"`
	WinCount       int                 `json:"winCount"`
	LossCount      int                 `json:"lossCount"`
	WinRate        float64             `json:"winRate"`
	TotalReturn    float64             `json:"totalReturn"`
	MaxDrawdown    float64             `json:"maxDrawdown"`
	SharpeRatio    float64             `json:"sharpeRatio"`
	AvgWin         float64             `json:"avgWin"`
	AvgLoss        float64             `json:"avgLoss"`
	ProfitFactor   float64             `json:"profitFactor"`
	AvgHoldTime    float64             `json:"avgHoldTime"`
	FinalCapital   float64             `json:"finalCapital"`
	Trades         []BacktestTradeResp `json:"trades"`
	StartTime      int64               `json:"startTime"`
	EndTime        int64               `json:"endTime"`
	CreateAt       time.Time           `json:"createAt"`
}

type SignalListReq struct {
	TokenAddress string `form:"tokenAddress"`
	Chain        string `form:"chain"`
	Source       string `form:"source"`
	Status       int    `form:"status"`
	KOLID        string `form:"kolId"`
	WalletID     string `form:"walletId"`
	Page         int    `form:"page,default=1"`
	Count        int    `form:"count,default=20"`
}

type SignalResp struct {
	ID           string                 `json:"id"`
	TokenAddress string                 `json:"tokenAddress"`
	TokenSymbol  string                 `json:"tokenSymbol"`
	Chain        string                 `json:"chain"`
	Source       string                 `json:"source"`
	SignalType   int                    `json:"signalType"`
	PriceEntry   float64                `json:"priceEntry"`
	PricePeak    float64                `json:"pricePeak"`
	PriceLow     float64                `json:"priceLow"`
	PriceCurrent float64                `json:"priceCurrent"`
	Timestamp    int64                  `json:"timestamp"`
	Status       int                    `json:"status"`
	KOLIDs       []string               `json:"kolIds"`
	WalletIDs    []string               `json:"walletIds"`
	Metadata     map[string]interface{} `json:"metadata"`
	CreateAt     time.Time              `json:"createAt"`
}

func (l *BacktestLogic) CreateConfig(ctx context.Context, req *CreateBacktestConfigReq) (*BacktestConfigResp, error) {
	config := &model.BacktestConfig{
		Name:                      req.Name,
		StrategyType:              req.StrategyType,
		StopLossPercent:           req.StopLossPercent,
		TakeProfitPercent:         req.TakeProfitPercent,
		TrailingStopPercent:       req.TrailingStopPercent,
		TrailingActivationPercent: req.TrailingActivationPercent,
		MaxHoldTime:               req.MaxHoldTime,
		PositionSizeType:          req.PositionSizeType,
		PositionSizeValue:         req.PositionSizeValue,
		WalletIDs:                 req.WalletIDs,
		SignalFilters:             req.SignalFilters,
	}

	if err := l.svcCtx.BacktestConfigModel.Insert(ctx, config); err != nil {
		return nil, err
	}

	return &BacktestConfigResp{
		ID:                        config.ID,
		Name:                      config.Name,
		StrategyType:              config.StrategyType,
		StopLossPercent:           config.StopLossPercent,
		TakeProfitPercent:         config.TakeProfitPercent,
		TrailingStopPercent:       config.TrailingStopPercent,
		TrailingActivationPercent: config.TrailingActivationPercent,
		MaxHoldTime:               config.MaxHoldTime,
		PositionSizeType:          config.PositionSizeType,
		PositionSizeValue:         config.PositionSizeValue,
		WalletIDs:                 config.WalletIDs,
		SignalFilters:             config.SignalFilters,
		CreateAt:                  config.CreateAt,
	}, nil
}

func (l *BacktestLogic) GetConfig(ctx context.Context, id string) (*BacktestConfigResp, error) {
	config, err := l.svcCtx.BacktestConfigModel.FindOne(ctx, id)
	if err != nil {
		return nil, err
	}

	return &BacktestConfigResp{
		ID:                        config.ID,
		Name:                      config.Name,
		StrategyType:              config.StrategyType,
		StopLossPercent:           config.StopLossPercent,
		TakeProfitPercent:         config.TakeProfitPercent,
		TrailingStopPercent:       config.TrailingStopPercent,
		TrailingActivationPercent: config.TrailingActivationPercent,
		MaxHoldTime:               config.MaxHoldTime,
		PositionSizeType:          config.PositionSizeType,
		PositionSizeValue:         config.PositionSizeValue,
		WalletIDs:                 config.WalletIDs,
		SignalFilters:             config.SignalFilters,
		CreateAt:                  config.CreateAt,
	}, nil
}

func (l *BacktestLogic) ListConfigs(ctx context.Context, page, count int64) ([]*BacktestConfigResp, int64, error) {
	list, total, err := l.svcCtx.BacktestConfigModel.FindMany(ctx, page, count)
	if err != nil {
		return nil, 0, err
	}

	result := make([]*BacktestConfigResp, len(list))
	for i, config := range list {
		result[i] = &BacktestConfigResp{
			ID:                        config.ID,
			Name:                      config.Name,
			StrategyType:              config.StrategyType,
			StopLossPercent:           config.StopLossPercent,
			TakeProfitPercent:         config.TakeProfitPercent,
			TrailingStopPercent:       config.TrailingStopPercent,
			TrailingActivationPercent: config.TrailingActivationPercent,
			MaxHoldTime:               config.MaxHoldTime,
			PositionSizeType:          config.PositionSizeType,
			PositionSizeValue:         config.PositionSizeValue,
			WalletIDs:                 config.WalletIDs,
			SignalFilters:             config.SignalFilters,
			CreateAt:                  config.CreateAt,
		}
	}

	return result, total, nil
}

func (l *BacktestLogic) RunBacktest(ctx context.Context, req *RunBacktestReq) (*BacktestResultResp, error) {
	config, err := l.svcCtx.BacktestConfigModel.FindOne(ctx, req.ConfigID)
	if err != nil {
		return nil, err
	}

	if req.StartTime == 0 {
		req.StartTime = time.Now().AddDate(0, -1, 0).Unix()
	}
	if req.EndTime == 0 {
		req.EndTime = time.Now().Unix()
	}
	if req.InitialCapital == 0 {
		req.InitialCapital = 10000
	}

	signals, err := l.svcCtx.SignalModel.FindActiveByTimeRange(ctx, req.StartTime, req.EndTime)
	if err != nil {
		return nil, err
	}

	if len(signals) == 0 {
		return nil, fmt.Errorf("no signals found in the specified time range")
	}

	backtestReq := &backtest.BacktestRequest{
		Signals:        signals,
		Config:         config,
		InitialCapital: req.InitialCapital,
	}

	var summary *backtest.BacktestSummary
	if config.StrategyType == string(backtest.StrategyTypeMultiWalletCopy) && len(req.WalletIDs) > 0 {
		wallets := make([]*model.Wallet, 0, len(req.WalletIDs))
		for _, wid := range req.WalletIDs {
			wallet, err := l.svcCtx.WalletModel.FindOne(ctx, wid)
			if err != nil {
				continue
			}
			wallets = append(wallets, wallet)
		}
		summary, err = l.engine.RunMultiWalletBacktest(ctx, backtestReq, wallets)
	} else {
		summary, err = l.engine.RunBacktest(ctx, backtestReq)
	}

	if err != nil {
		return nil, err
	}

	result := &model.BacktestResult{
		ConfigID:       req.ConfigID,
		TotalSignals:   summary.TotalSignals,
		ExecutedTrades: summary.ExecutedTrades,
		WinCount:       summary.WinCount,
		LossCount:      summary.LossCount,
		WinRate:        summary.WinRate,
		TotalReturn:    summary.TotalReturn,
		MaxDrawdown:    summary.MaxDrawdown,
		SharpeRatio:    summary.SharpeRatio,
		AvgWin:         summary.AvgWin,
		AvgLoss:        summary.AvgLoss,
		ProfitFactor:   summary.ProfitFactor,
		AvgHoldTime:    summary.AvgHoldTime,
		StartTime:      req.StartTime,
		EndTime:        req.EndTime,
	}

	result.Trades = make([]model.TradeResult, len(summary.Trades))
	for i, t := range summary.Trades {
		result.Trades[i] = model.TradeResult{
			SignalID:     t.SignalID,
			TokenAddress: t.TokenAddress,
			EntryPrice:   t.EntryPrice,
			ExitPrice:    t.ExitPrice,
			Pnl:          t.Pnl,
			PnlPercent:   t.PnlPercent,
			HoldDuration: t.HoldDuration,
			ExitReason:   string(t.ExitReason),
		}
	}

	if err := l.svcCtx.BacktestResultModel.Insert(ctx, result); err != nil {
		return nil, err
	}

	return l.convertToResultResp(result), nil
}

func (l *BacktestLogic) GetResult(ctx context.Context, id string) (*BacktestResultResp, error) {
	result, err := l.svcCtx.BacktestResultModel.FindOne(ctx, id)
	if err != nil {
		return nil, err
	}
	return l.convertToResultResp(result), nil
}

func (l *BacktestLogic) ListResults(ctx context.Context, configID string, page, count int64) ([]*BacktestResultResp, int64, error) {
	list, total, err := l.svcCtx.BacktestResultModel.FindByConfigID(ctx, configID, page, count)
	if err != nil {
		return nil, 0, err
	}

	result := make([]*BacktestResultResp, len(list))
	for i, r := range list {
		result[i] = l.convertToResultResp(r)
	}

	return result, total, nil
}

func (l *BacktestLogic) ListSignals(ctx context.Context, req SignalListReq) ([]*SignalResp, int64, error) {
	filter := make(map[string]interface{})
	if req.TokenAddress != "" {
		filter["token_address"] = req.TokenAddress
	}
	if req.Chain != "" {
		filter["chain"] = req.Chain
	}
	if req.Source != "" {
		filter["source"] = req.Source
	}
	if req.Status >= 0 {
		filter["status"] = req.Status
	}
	if req.KOLID != "" {
		filter["kol_ids"] = req.KOLID
	}
	if req.WalletID != "" {
		filter["wallet_ids"] = req.WalletID
	}

	bsonFilter := make(map[string]interface{})
	for k, v := range filter {
		bsonFilter[k] = v
	}

	list, total, err := l.svcCtx.SignalModel.FindMany(ctx, bsonFilter, int64(req.Page), int64(req.Count))
	if err != nil {
		return nil, 0, err
	}

	result := make([]*SignalResp, len(list))
	for i, s := range list {
		result[i] = &SignalResp{
			ID:           s.ID,
			TokenAddress: s.TokenAddress,
			TokenSymbol:  s.TokenSymbol,
			Chain:        s.Chain,
			Source:       s.Source,
			SignalType:   int(s.SignalType),
			PriceEntry:   s.PriceEntry,
			PricePeak:    s.PricePeak,
			PriceLow:     s.PriceLow,
			PriceCurrent: s.PriceCurrent,
			Timestamp:    s.Timestamp,
			Status:       int(s.Status),
			KOLIDs:       s.KOLIDs,
			WalletIDs:    s.WalletIDs,
			Metadata:     s.Metadata,
			CreateAt:     s.CreateAt,
		}
	}

	return result, total, nil
}

func (l *BacktestLogic) convertToResultResp(result *model.BacktestResult) *BacktestResultResp {
	trades := make([]BacktestTradeResp, len(result.Trades))
	for i, t := range result.Trades {
		trades[i] = BacktestTradeResp{
			SignalID:     t.SignalID,
			TokenAddress: t.TokenAddress,
			EntryPrice:   t.EntryPrice,
			ExitPrice:    t.ExitPrice,
			Pnl:          t.Pnl,
			PnlPercent:   t.PnlPercent,
			HoldDuration: t.HoldDuration,
			ExitReason:   t.ExitReason,
		}
	}

	return &BacktestResultResp{
		ID:             result.ID,
		ConfigID:       result.ConfigID,
		TotalSignals:   result.TotalSignals,
		ExecutedTrades: result.ExecutedTrades,
		WinCount:       result.WinCount,
		LossCount:      result.LossCount,
		WinRate:        result.WinRate,
		TotalReturn:    result.TotalReturn,
		MaxDrawdown:    result.MaxDrawdown,
		SharpeRatio:    result.SharpeRatio,
		AvgWin:         result.AvgWin,
		AvgLoss:        result.AvgLoss,
		ProfitFactor:   result.ProfitFactor,
		AvgHoldTime:    result.AvgHoldTime,
		Trades:         trades,
		StartTime:      result.StartTime,
		EndTime:        result.EndTime,
		CreateAt:       result.CreateAt,
	}
}
