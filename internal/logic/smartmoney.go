package logic

import (
	"AIWorkHelper/internal/model"
	"AIWorkHelper/internal/svc"
	"AIWorkHelper/pkg/curl"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/tmc/langchaingo/embeddings"
	"go.mongodb.org/mongo-driver/bson"
)

type SmartMoneyLogic struct {
	svcCtx         *svc.ServiceContext
	duneClient     *DuneClient
	xClient        *XClient
	fourMemeClient *FourMemeClient
	embedder       embeddings.Embedder
}

type DuneClient struct {
	apiKey string
	client *curl.Curl
}

type XClient struct {
	apiKey    string
	apiSecret string
	client    *curl.Curl
}

type FourMemeClient struct {
	client *curl.Curl
}

func NewSmartMoneyLogic(svcCtx *svc.ServiceContext) *SmartMoneyLogic {
	return &SmartMoneyLogic{
		svcCtx:         svcCtx,
		duneClient:     &DuneClient{client: curl.NewCurl()},
		xClient:        &XClient{client: curl.NewCurl()},
		fourMemeClient: &FourMemeClient{client: curl.NewCurl()},
		embedder:       embeddings.NewEmbedder(svcCtx.LLMs),
	}
}

type WalletAnalysisReq struct {
	Address string `json:"address" binding:"required"`
	Chain   string `json:"chain"`
}

type WalletAnalysisResp struct {
	ID             string    `json:"id"`
	Address        string    `json:"address"`
	Chain          string    `json:"chain"`
	Type           string    `json:"type"`
	TotalProfit    float64   `json:"totalProfit"`
	TotalLoss      float64   `json:"totalLoss"`
	WinRate        float64   `json:"winRate"`
	AvgHoldTime    float64   `json:"avgHoldTime"`
	TradesCount    int       `json:"tradesCount"`
	SuccessTrades  int       `json:"successTrades"`
	FailedTrades   int       `json:"failedTrades"`
	Tags           []string  `json:"tags"`
	LastActiveTime int64     `json:"lastActiveTime"`
	CreateAt       time.Time `json:"createAt"`
}

type KOLAnalysisReq struct {
	Handle   string `json:"handle" binding:"required"`
	Platform string `json:"platform"`
}

type KOLAnalysisResp struct {
	ID           string    `json:"id"`
	Handle       string    `json:"handle"`
	Platform     string    `json:"platform"`
	Followers    int64     `json:"followers"`
	SuccessRate  float64   `json:"successRate"`
	AvgReturn    float64   `json:"avgReturn"`
	TotalSignals int       `json:"totalSignals"`
	WinCount     int       `json:"winCount"`
	LossCount    int       `json:"lossCount"`
	Tags         []string  `json:"tags"`
	CreateAt     time.Time `json:"createAt"`
}

type WalletRankingReq struct {
	SortBy string `form:"sortBy"`
	Order  string `form:"order"`
	Page   int    `form:"page"`
	Count  int    `form:"count"`
}

type WalletRankingResp struct {
	Count int64                 `json:"count"`
	List  []*WalletAnalysisResp `json:"list"`
}

type KOLRankingReq struct {
	SortBy string `form:"sortBy"`
	Order  string `form:"order"`
	Page   int    `form:"page"`
	Count  int    `form:"count"`
}

type KOLRankingResp struct {
	Count int64              `json:"count"`
	List  []*KOLAnalysisResp `json:"list"`
}

type SignalKOLRelationReq struct {
	SignalID string `json:"signalId" binding:"required"`
}

type SignalKOLRelationResp struct {
	SignalID string                 `json:"signalId"`
	KOLs     []KOLWithConfidence    `json:"kols"`
	Wallets  []WalletWithConfidence `json:"wallets"`
}

type KOLWithConfidence struct {
	ID          string  `json:"id"`
	Handle      string  `json:"handle"`
	Platform    string  `json:"platform"`
	Confidence  float64 `json:"confidence"`
	SuccessRate float64 `json:"successRate"`
	AvgReturn   float64 `json:"avgReturn"`
}

type WalletWithConfidence struct {
	ID          string  `json:"id"`
	Address     string  `json:"address"`
	Confidence  float64 `json:"confidence"`
	WinRate     float64 `json:"winRate"`
	TotalProfit float64 `json:"totalProfit"`
}

type CopyTradingPlanReq struct {
	Capital      float64 `json:"capital"`
	RiskLevel    string  `json:"riskLevel"`
	MaxWallets   int     `json:"maxWallets"`
	StrategyType string  `json:"strategyType"`
}

type CopyTradingPlanResp struct {
	PlanID          string             `json:"planId"`
	SelectedWallets []WalletAllocation `json:"selectedWallets"`
	TotalCapital    float64            `json:"totalCapital"`
	ExpectedReturn  float64            `json:"expectedReturn"`
	RiskScore       float64            `json:"riskScore"`
}

type WalletAllocation struct {
	WalletID    string  `json:"walletId"`
	Address     string  `json:"address"`
	Allocation  float64 `json:"allocation"`
	Weight      float64 `json:"weight"`
	ExpectedPnl float64 `json:"expectedPnl"`
}

func (l *SmartMoneyLogic) AnalyzeWallet(ctx context.Context, req *WalletAnalysisReq) (*WalletAnalysisResp, error) {
	wallet, err := l.svcCtx.WalletModel.FindByAddress(ctx, req.Address)
	if err != nil && err != model.ErrNotFound {
		return nil, err
	}

	if wallet == nil {
		wallet = &model.Wallet{
			Address: req.Address,
			Chain:   req.Chain,
			Type:    "unknown",
		}
	}

	trades, _, err := l.svcCtx.TradeModel.FindByWalletID(ctx, wallet.ID, 1, 1000)
	if err != nil {
		trades = []*model.Trade{}
	}

	l.calculateWalletStats(wallet, trades)

	tags := l.generateWalletTags(wallet)
	wallet.Tags = tags

	embedding, err := l.generateWalletEmbedding(ctx, wallet)
	if err == nil {
		wallet.Embedding = embedding
	}

	if wallet.ID == "" {
		if err := l.svcCtx.WalletModel.Insert(ctx, wallet); err != nil {
			return nil, err
		}
	} else {
		if err := l.svcCtx.WalletModel.Update(ctx, wallet); err != nil {
			return nil, err
		}
	}

	return &WalletAnalysisResp{
		ID:             wallet.ID,
		Address:        wallet.Address,
		Chain:          wallet.Chain,
		Type:           wallet.Type,
		TotalProfit:    wallet.TotalProfit,
		TotalLoss:      wallet.TotalLoss,
		WinRate:        wallet.WinRate,
		AvgHoldTime:    wallet.AvgHoldTime,
		TradesCount:    wallet.TradesCount,
		SuccessTrades:  wallet.SuccessTrades,
		FailedTrades:   wallet.FailedTrades,
		Tags:           wallet.Tags,
		LastActiveTime: wallet.LastActiveTime,
		CreateAt:       wallet.CreateAt,
	}, nil
}

func (l *SmartMoneyLogic) AnalyzeKOL(ctx context.Context, req *KOLAnalysisReq) (*KOLAnalysisResp, error) {
	kol, err := l.svcCtx.KOLModel.FindByHandle(ctx, req.Handle)
	if err != nil && err != model.ErrNotFound {
		return nil, err
	}

	if kol == nil {
		kol = &model.KOL{
			Handle:   req.Handle,
			Platform: req.Platform,
		}
	}

	signals, _, err := l.svcCtx.SignalModel.FindMany(ctx, bson.M{"kol_ids": kol.ID}, 1, 1000)
	if err != nil {
		signals = []*model.Signal{}
	}

	l.calculateKOLStats(kol, signals)

	tags := l.generateKOLTags(kol)
	kol.Tags = tags

	embedding, err := l.generateKOLEmbedding(ctx, kol)
	if err == nil {
		kol.Embedding = embedding
	}

	if kol.ID == "" {
		if err := l.svcCtx.KOLModel.Insert(ctx, kol); err != nil {
			return nil, err
		}
	} else {
		if err := l.svcCtx.KOLModel.Update(ctx, kol); err != nil {
			return nil, err
		}
	}

	return &KOLAnalysisResp{
		ID:           kol.ID,
		Handle:       kol.Handle,
		Platform:     kol.Platform,
		Followers:    kol.Followers,
		SuccessRate:  kol.SuccessRate,
		AvgReturn:    kol.AvgReturn,
		TotalSignals: kol.TotalSignals,
		WinCount:     kol.WinCount,
		LossCount:    kol.LossCount,
		Tags:         kol.Tags,
		CreateAt:     kol.CreateAt,
	}, nil
}

func (l *SmartMoneyLogic) GetWalletRanking(ctx context.Context, req WalletRankingReq) (*WalletRankingResp, error) {
	sortField := "win_rate"
	switch req.SortBy {
	case "totalProfit":
		sortField = "total_profit"
	case "tradesCount":
		sortField = "trades_count"
	case "avgReturn":
		sortField = "win_rate"
	}

	filter := bson.M{}
	list, total, err := l.svcCtx.WalletModel.FindMany(ctx, filter, int64(req.Page), int64(req.Count))
	if err != nil {
		return nil, err
	}

	result := make([]*WalletAnalysisResp, len(list))
	for i, w := range list {
		result[i] = &WalletAnalysisResp{
			ID:             w.ID,
			Address:        w.Address,
			Chain:          w.Chain,
			Type:           w.Type,
			TotalProfit:    w.TotalProfit,
			TotalLoss:      w.TotalLoss,
			WinRate:        w.WinRate,
			AvgHoldTime:    w.AvgHoldTime,
			TradesCount:    w.TradesCount,
			SuccessTrades:  w.SuccessTrades,
			FailedTrades:   w.FailedTrades,
			Tags:           w.Tags,
			LastActiveTime: w.LastActiveTime,
			CreateAt:       w.CreateAt,
		}
	}

	sort.Slice(result, func(i, j int) bool {
		switch req.SortBy {
		case "totalProfit":
			if req.Order == "asc" {
				return result[i].TotalProfit < result[j].TotalProfit
			}
			return result[i].TotalProfit > result[j].TotalProfit
		case "tradesCount":
			if req.Order == "asc" {
				return result[i].TradesCount < result[j].TradesCount
			}
			return result[i].TradesCount > result[j].TradesCount
		default:
			if req.Order == "asc" {
				return result[i].WinRate < result[j].WinRate
			}
			return result[i].WinRate > result[j].WinRate
		}
	})

	return &WalletRankingResp{
		Count: total,
		List:  result,
	}, nil
}

func (l *SmartMoneyLogic) GetKOLRanking(ctx context.Context, req KOLRankingReq) (*KOLRankingResp, error) {
	filter := bson.M{}
	list, total, err := l.svcCtx.KOLModel.FindMany(ctx, filter, int64(req.Page), int64(req.Count))
	if err != nil {
		return nil, err
	}

	result := make([]*KOLAnalysisResp, len(list))
	for i, k := range list {
		result[i] = &KOLAnalysisResp{
			ID:           k.ID,
			Handle:       k.Handle,
			Platform:     k.Platform,
			Followers:    k.Followers,
			SuccessRate:  k.SuccessRate,
			AvgReturn:    k.AvgReturn,
			TotalSignals: k.TotalSignals,
			WinCount:     k.WinCount,
			LossCount:    k.LossCount,
			Tags:         k.Tags,
			CreateAt:     k.CreateAt,
		}
	}

	sort.Slice(result, func(i, j int) bool {
		switch req.SortBy {
		case "avgReturn":
			if req.Order == "asc" {
				return result[i].AvgReturn < result[j].AvgReturn
			}
			return result[i].AvgReturn > result[j].AvgReturn
		case "followers":
			if req.Order == "asc" {
				return result[i].Followers < result[j].Followers
			}
			return result[i].Followers > result[j].Followers
		default:
			if req.Order == "asc" {
				return result[i].SuccessRate < result[j].SuccessRate
			}
			return result[i].SuccessRate > result[j].SuccessRate
		}
	})

	return &KOLRankingResp{
		Count: total,
		List:  result,
	}, nil
}

func (l *SmartMoneyLogic) GetSignalRelations(ctx context.Context, req *SignalKOLRelationReq) (*SignalKOLRelationResp, error) {
	signal, err := l.svcCtx.SignalModel.FindOne(ctx, req.SignalID)
	if err != nil {
		return nil, err
	}

	kols := make([]KOLWithConfidence, 0)
	for _, kolID := range signal.KOLIDs {
		kol, err := l.svcCtx.KOLModel.FindOne(ctx, kolID)
		if err != nil {
			continue
		}

		confidence := l.calculateKOLSignalConfidence(kol, signal)
		kols = append(kols, KOLWithConfidence{
			ID:          kol.ID,
			Handle:      kol.Handle,
			Platform:    kol.Platform,
			Confidence:  confidence,
			SuccessRate: kol.SuccessRate,
			AvgReturn:   kol.AvgReturn,
		})
	}

	sort.Slice(kols, func(i, j int) bool {
		return kols[i].Confidence > kols[j].Confidence
	})

	wallets := make([]WalletWithConfidence, 0)
	for _, walletID := range signal.WalletIDs {
		wallet, err := l.svcCtx.WalletModel.FindOne(ctx, walletID)
		if err != nil {
			continue
		}

		confidence := l.calculateWalletSignalConfidence(wallet, signal)
		wallets = append(wallets, WalletWithConfidence{
			ID:          wallet.ID,
			Address:     wallet.Address,
			Confidence:  confidence,
			WinRate:     wallet.WinRate,
			TotalProfit: wallet.TotalProfit,
		})
	}

	sort.Slice(wallets, func(i, j int) bool {
		return wallets[i].Confidence > wallets[j].Confidence
	})

	return &SignalKOLRelationResp{
		SignalID: req.SignalID,
		KOLs:     kols,
		Wallets:  wallets,
	}, nil
}

func (l *SmartMoneyLogic) GenerateCopyTradingPlan(ctx context.Context, req *CopyTradingPlanReq) (*CopyTradingPlanResp, error) {
	wallets, _, err := l.svcCtx.WalletModel.FindMany(ctx, bson.M{}, 1, 1000)
	if err != nil {
		return nil, err
	}

	if len(wallets) == 0 {
		return nil, fmt.Errorf("no wallets available")
	}

	scoredWallets := l.scoreWalletsForCopyTrading(wallets, req.RiskLevel)

	maxWallets := req.MaxWallets
	if maxWallets > len(scoredWallets) {
		maxWallets = len(scoredWallets)
	}
	selectedWallets := scoredWallets[:maxWallets]

	totalWeight := 0.0
	for _, sw := range selectedWallets {
		totalWeight += sw.Score
	}

	allocations := make([]WalletAllocation, len(selectedWallets))
	expectedReturn := 0.0
	for i, sw := range selectedWallets {
		weight := sw.Score / totalWeight
		allocation := req.Capital * weight
		expectedPnl := allocation * sw.ExpectedReturn / 100

		allocations[i] = WalletAllocation{
			WalletID:    sw.Wallet.ID,
			Address:     sw.Wallet.Address,
			Allocation:  allocation,
			Weight:      weight,
			ExpectedPnl: expectedPnl,
		}
		expectedReturn += expectedPnl
	}

	riskScore := l.calculatePlanRiskScore(selectedWallets)

	return &CopyTradingPlanResp{
		PlanID:          fmt.Sprintf("plan_%d", time.Now().Unix()),
		SelectedWallets: allocations,
		TotalCapital:    req.Capital,
		ExpectedReturn:  expectedReturn,
		RiskScore:       riskScore,
	}, nil
}

func (l *SmartMoneyLogic) calculateWalletStats(wallet *model.Wallet, trades []*model.Trade) {
	if len(trades) == 0 {
		return
	}

	wallet.TradesCount = len(trades)
	totalProfit, totalLoss := 0.0, 0.0
	winCount, lossCount := 0, 0
	totalHoldTime := 0.0
	lastActiveTime := int64(0)

	for _, trade := range trades {
		if trade.Pnl > 0 {
			totalProfit += trade.Pnl
			winCount++
		} else {
			totalLoss += math.Abs(trade.Pnl)
			lossCount++
		}
		totalHoldTime += trade.HoldDuration

		if trade.ExitTime > lastActiveTime {
			lastActiveTime = trade.ExitTime
		}
	}

	wallet.TotalProfit = totalProfit
	wallet.TotalLoss = totalLoss
	wallet.WinRate = float64(winCount) / float64(len(trades)) * 100
	wallet.SuccessTrades = winCount
	wallet.FailedTrades = lossCount
	wallet.AvgHoldTime = totalHoldTime / float64(len(trades))
	wallet.LastActiveTime = lastActiveTime
}

func (l *SmartMoneyLogic) calculateKOLStats(kol *model.KOL, signals []*model.Signal) {
	if len(signals) == 0 {
		return
	}

	kol.TotalSignals = len(signals)
	winCount, lossCount := 0, 0
	totalReturn, maxReturn, minReturn := 0.0, -999999.0, 999999.0

	for _, signal := range signals {
		priceChange := (signal.PriceCurrent - signal.PriceEntry) / signal.PriceEntry * 100
		totalReturn += priceChange

		if priceChange > 0 {
			winCount++
		} else {
			lossCount++
		}

		if priceChange > maxReturn {
			maxReturn = priceChange
		}
		if priceChange < minReturn {
			minReturn = priceChange
		}
	}

	kol.WinCount = winCount
	kol.LossCount = lossCount
	kol.SuccessRate = float64(winCount) / float64(len(signals)) * 100
	kol.AvgReturn = totalReturn / float64(len(signals))
}

func (l *SmartMoneyLogic) generateWalletTags(wallet *model.Wallet) []string {
	tags := []string{}

	if wallet.WinRate >= 70 {
		tags = append(tags, "高频赢家")
	} else if wallet.WinRate >= 50 {
		tags = append(tags, "稳健盈利")
	}

	if wallet.AvgHoldTime < 1 {
		tags = append(tags, "短线高手")
	} else if wallet.AvgHoldTime > 24 {
		tags = append(tags, "长期持有者")
	}

	if wallet.TotalProfit > wallet.TotalLoss*2 {
		tags = append(tags, "高利润比")
	}

	if wallet.TradesCount > 50 {
		tags = append(tags, "活跃交易者")
	}

	return tags
}

func (l *SmartMoneyLogic) generateKOLTags(kol *model.KOL) []string {
	tags := []string{}

	if kol.SuccessRate >= 80 {
		tags = append(tags, "神级预测")
	} else if kol.SuccessRate >= 60 {
		tags = append(tags, "优质信号源")
	}

	if kol.AvgReturn > 100 {
		tags = append(tags, "高收益")
	}

	if kol.Followers > 100000 {
		tags = append(tags, "大V")
	}

	return tags
}

func (l *SmartMoneyLogic) generateWalletEmbedding(ctx context.Context, wallet *model.Wallet) ([]float32, error) {
	text := fmt.Sprintf("钱包地址 %s，胜率 %.2f%%，总利润 %.2f，平均持仓 %.2f 小时，标签: %v",
		wallet.Address, wallet.WinRate, wallet.TotalProfit, wallet.AvgHoldTime, wallet.Tags)

	return l.embedder.EmbedString(ctx, text)
}

func (l *SmartMoneyLogic) generateKOLEmbedding(ctx context.Context, kol *model.KOL) ([]float32, error) {
	text := fmt.Sprintf("KOL %s，平台 %s，成功率 %.2f%%，平均收益 %.2f%%，总信号数 %d，标签: %v",
		kol.Handle, kol.Platform, kol.SuccessRate, kol.AvgReturn, kol.TotalSignals, kol.Tags)

	return l.embedder.EmbedString(ctx, text)
}

func (l *SmartMoneyLogic) calculateKOLSignalConfidence(kol *model.KOL, signal *model.Signal) float64 {
	confidence := kol.SuccessRate * 0.4
	confidence += kol.AvgReturn * 0.3

	if kol.TotalSignals > 20 {
		confidence += 10
	}

	if confidence > 100 {
		confidence = 100
	}

	return confidence
}

func (l *SmartMoneyLogic) calculateWalletSignalConfidence(wallet *model.Wallet, signal *model.Signal) float64 {
	confidence := wallet.WinRate * 0.5
	confidence += (wallet.TotalProfit / 1000) * 0.3

	if wallet.TradesCount > 30 {
		confidence += 10
	}

	if confidence > 100 {
		confidence = 100
	}

	return confidence
}

type ScoredWallet struct {
	Wallet         *model.Wallet
	Score          float64
	ExpectedReturn float64
}

func (l *SmartMoneyLogic) scoreWalletsForCopyTrading(wallets []*model.Wallet, riskLevel string) []*ScoredWallet {
	scored := make([]*ScoredWallet, 0, len(wallets))

	for _, w := range wallets {
		score := w.WinRate * 0.4
		score += (w.TotalProfit / (w.TotalProfit + w.TotalLoss + 1)) * 30
		score += math.Min(float64(w.TradesCount)/10, 10)

		expectedReturn := w.WinRate * w.TotalProfit / float64(w.TradesCount+1) / 100

		if riskLevel == "low" {
			score *= (100 - w.TotalLoss/(w.TotalProfit+1)*10) / 100
		} else if riskLevel == "high" {
			score *= 1.2
		}

		scored = append(scored, &ScoredWallet{
			Wallet:         w,
			Score:          score,
			ExpectedReturn: expectedReturn,
		})
	}

	sort.Slice(scored, func(i, j int) bool {
		return scored[i].Score > scored[j].Score
	})

	return scored
}

func (l *SmartMoneyLogic) calculatePlanRiskScore(wallets []*ScoredWallet) float64 {
	if len(wallets) == 0 {
		return 0
	}

	avgWinRate := 0.0
	variance := 0.0

	for _, w := range wallets {
		avgWinRate += w.Wallet.WinRate
	}
	avgWinRate /= float64(len(wallets))

	for _, w := range wallets {
		variance += math.Pow(w.Wallet.WinRate-avgWinRate, 2)
	}
	variance /= float64(len(wallets))

	riskScore := math.Sqrt(variance)

	return riskScore
}

func (l *SmartMoneyLogic) FetchDuneData(ctx context.Context, queryID string) (map[string]interface{}, error) {
	url := fmt.Sprintf("https://api.dune.com/api/v1/query/%s/execute", queryID)
	headers := map[string]string{
		"X-Dune-API-Key": l.duneClient.apiKey,
		"Content-Type":   "application/json",
	}

	resp, err := l.duneClient.client.Post(url, headers, []byte("{}"))
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}

	return result, nil
}

func (l *SmartMoneyLogic) ProcessXData(ctx context.Context, mentions []string) ([]*model.Signal, error) {
	signals := make([]*model.Signal, 0)

	for _, mention := range mentions {
		signal := &model.Signal{
			Source: "twitter_mention",
			Status: model.SignalStatusPending,
			Metadata: map[string]interface{}{
				"mention": mention,
			},
			Timestamp: time.Now().Unix(),
		}

		signals = append(signals, signal)
	}

	return signals, nil
}

func (l *SmartMoneyLogic) FetchFourMemeSignals(ctx context.Context) ([]*model.Signal, error) {
	url := "https://api.four.meme/signals"

	resp, err := l.fourMemeClient.client.Get(url, nil)
	if err != nil {
		return nil, err
	}

	var apiResponse struct {
		Data []struct {
			TokenAddress string  `json:"token_address"`
			TokenSymbol  string  `json:"token_symbol"`
			Price        float64 `json:"price"`
			Timestamp    int64   `json:"timestamp"`
		} `json:"data"`
	}

	if err := json.Unmarshal(resp, &apiResponse); err != nil {
		return nil, err
	}

	signals := make([]*model.Signal, len(apiResponse.Data))
	for i, d := range apiResponse.Data {
		signals[i] = &model.Signal{
			TokenAddress: d.TokenAddress,
			TokenSymbol:  d.TokenSymbol,
			PriceEntry:   d.Price,
			Source:       "four_meme",
			SignalType:   model.SignalTypeTokenLaunch,
			Status:       model.SignalStatusActive,
			Timestamp:    d.Timestamp,
		}
	}

	return signals, nil
}

func (l *SmartMoneyLogic) SyncSignalsFromSources(ctx context.Context) error {
	fourMemeSignals, err := l.FetchFourMemeSignals(ctx)
	if err == nil && len(fourMemeSignals) > 0 {
		for _, signal := range fourMemeSignals {
			existing, err := l.svcCtx.SignalModel.FindByTokenAddress(ctx, signal.TokenAddress)
			if err == nil && existing != nil {
				signal.ID = existing.ID
				l.svcCtx.SignalModel.Update(ctx, signal)
			} else {
				l.svcCtx.SignalModel.Insert(ctx, signal)
			}
		}
	}

	return nil
}
