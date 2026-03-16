package ws

import (
	"AIWorkHelper/internal/logic"
	"AIWorkHelper/internal/svc"
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type SignalAnalysisSession struct {
	ID              string
	UserID          string
	Conn            *websocket.Conn
	Logic           *logic.BacktestLogic
	SmartMoneyLogic *logic.SmartMoneyLogic
	Cancel          context.CancelFunc
	MessageChan     chan *SignalAnalysisMessage
	mu              sync.RWMutex
	LastActivity    time.Time
}

type SignalAnalysisMessage struct {
	Type      string                 `json:"type"`
	Action    string                 `json:"action"`
	Data      map[string]interface{} `json:"data"`
	SessionID string                 `json:"sessionId"`
	Timestamp int64                  `json:"timestamp"`
}

type SignalAnalysisResponse struct {
	Type      string      `json:"type"`
	Action    string      `json:"action"`
	Data      interface{} `json:"data"`
	Success   bool        `json:"success"`
	Error     string      `json:"error,omitempty"`
	Timestamp int64       `json:"timestamp"`
}

type SignalAnalysisManager struct {
	sessions map[string]*SignalAnalysisSession
	mu       sync.RWMutex
	svcCtx   *svc.ServiceContext
}

func NewSignalAnalysisManager(svcCtx *svc.ServiceContext) *SignalAnalysisManager {
	return &SignalAnalysisManager{
		sessions: make(map[string]*SignalAnalysisSession),
		svcCtx:   svcCtx,
	}
}

func (m *SignalAnalysisManager) CreateSession(sessionID, userID string, conn *websocket.Conn) *SignalAnalysisSession {
	ctx, cancel := context.WithCancel(context.Background())

	session := &SignalAnalysisSession{
		ID:              sessionID,
		UserID:          userID,
		Conn:            conn,
		Logic:           logic.NewBacktestLogic(m.svcCtx),
		SmartMoneyLogic: logic.NewSmartMoneyLogic(m.svcCtx),
		Cancel:          cancel,
		MessageChan:     make(chan *SignalAnalysisMessage, 100),
		LastActivity:    time.Now(),
	}

	m.mu.Lock()
	m.sessions[sessionID] = session
	m.mu.Unlock()

	go session.messageHandler()
	go session.keepAlive(ctx)

	return session
}

func (m *SignalAnalysisManager) GetSession(sessionID string) (*SignalAnalysisSession, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	session, exists := m.sessions[sessionID]
	return session, exists
}

func (m *SignalAnalysisManager) RemoveSession(sessionID string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if session, exists := m.sessions[sessionID]; exists {
		session.Cancel()
		close(session.MessageChan)
		delete(m.sessions, sessionID)
	}
}

func (m *SignalAnalysisManager) BroadcastToUser(userID string, message *SignalAnalysisResponse) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, session := range m.sessions {
		if session.UserID == userID {
			select {
			case session.MessageChan <- &SignalAnalysisMessage{
				Type:      "broadcast",
				Action:    message.Action,
				Data:      map[string]interface{}{"broadcast": message.Data},
				SessionID: session.ID,
				Timestamp: time.Now().Unix(),
			}:
			default:
			}
		}
	}
}

func (m *SignalAnalysisManager) GetActiveSessionsCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return len(m.sessions)
}

func (s *SignalAnalysisSession) messageHandler() {
	for msg := range s.MessageChan {
		s.handleMessage(msg)
	}
}

func (s *SignalAnalysisSession) handleMessage(msg *SignalAnalysisMessage) {
	s.mu.Lock()
	s.LastActivity = time.Now()
	s.mu.Unlock()

	var response *SignalAnalysisResponse

	switch msg.Action {
	case "analyze_signal":
		response = s.handleAnalyzeSignal(msg.Data)
	case "run_backtest":
		response = s.handleRunBacktest(msg.Data)
	case "get_wallet_analysis":
		response = s.handleGetWalletAnalysis(msg.Data)
	case "get_kol_analysis":
		response = s.handleGetKOLAnalysis(msg.Data)
	case "generate_copy_plan":
		response = s.handleGenerateCopyPlan(msg.Data)
	case "get_signal_relations":
		response = s.handleGetSignalRelations(msg.Data)
	case "list_signals":
		response = s.handleListSignals(msg.Data)
	case "list_backtest_configs":
		response = s.handleListBacktestConfigs(msg.Data)
	case "create_backtest_config":
		response = s.handleCreateBacktestConfig(msg.Data)
	case "get_backtest_result":
		response = s.handleGetBacktestResult(msg.Data)
	case "ping":
		response = &SignalAnalysisResponse{
			Type:      "pong",
			Action:    "pong",
			Success:   true,
			Timestamp: time.Now().Unix(),
		}
	default:
		response = &SignalAnalysisResponse{
			Type:      "error",
			Action:    msg.Action,
			Success:   false,
			Error:     "unknown action",
			Timestamp: time.Now().Unix(),
		}
	}

	s.sendResponse(response)
}

func (s *SignalAnalysisSession) handleAnalyzeSignal(data map[string]interface{}) *SignalAnalysisResponse {
	signalID, ok := data["signalId"].(string)
	if !ok || signalID == "" {
		return &SignalAnalysisResponse{
			Type:      "error",
			Action:    "analyze_signal",
			Success:   false,
			Error:     "signalId is required",
			Timestamp: time.Now().Unix(),
		}
	}

	relations, err := s.SmartMoneyLogic.GetSignalRelations(context.Background(), &logic.SignalKOLRelationReq{
		SignalID: signalID,
	})

	if err != nil {
		return &SignalAnalysisResponse{
			Type:      "error",
			Action:    "analyze_signal",
			Success:   false,
			Error:     err.Error(),
			Timestamp: time.Now().Unix(),
		}
	}

	return &SignalAnalysisResponse{
		Type:      "success",
		Action:    "analyze_signal",
		Data:      relations,
		Success:   true,
		Timestamp: time.Now().Unix(),
	}
}

func (s *SignalAnalysisSession) handleRunBacktest(data map[string]interface{}) *SignalAnalysisResponse {
	configID, ok := data["configId"].(string)
	if !ok || configID == "" {
		return &SignalAnalysisResponse{
			Type:      "error",
			Action:    "run_backtest",
			Success:   false,
			Error:     "configId is required",
			Timestamp: time.Now().Unix(),
		}
	}

	req := &logic.RunBacktestReq{
		ConfigID:       configID,
		InitialCapital: 10000,
	}

	if startTime, ok := data["startTime"].(float64); ok {
		req.StartTime = int64(startTime)
	}
	if endTime, ok := data["endTime"].(float64); ok {
		req.EndTime = int64(endTime)
	}
	if capital, ok := data["initialCapital"].(float64); ok {
		req.InitialCapital = capital
	}

	result, err := s.Logic.RunBacktest(context.Background(), req)
	if err != nil {
		return &SignalAnalysisResponse{
			Type:      "error",
			Action:    "run_backtest",
			Success:   false,
			Error:     err.Error(),
			Timestamp: time.Now().Unix(),
		}
	}

	return &SignalAnalysisResponse{
		Type:      "success",
		Action:    "run_backtest",
		Data:      result,
		Success:   true,
		Timestamp: time.Now().Unix(),
	}
}

func (s *SignalAnalysisSession) handleGetWalletAnalysis(data map[string]interface{}) *SignalAnalysisResponse {
	address, ok := data["address"].(string)
	if !ok || address == "" {
		return &SignalAnalysisResponse{
			Type:      "error",
			Action:    "get_wallet_analysis",
			Success:   false,
			Error:     "address is required",
			Timestamp: time.Now().Unix(),
		}
	}

	chain, _ := data["chain"].(string)

	req := &logic.WalletAnalysisReq{
		Address: address,
		Chain:   chain,
	}

	wallet, err := s.SmartMoneyLogic.AnalyzeWallet(context.Background(), req)
	if err != nil {
		return &SignalAnalysisResponse{
			Type:      "error",
			Action:    "get_wallet_analysis",
			Success:   false,
			Error:     err.Error(),
			Timestamp: time.Now().Unix(),
		}
	}

	return &SignalAnalysisResponse{
		Type:      "success",
		Action:    "get_wallet_analysis",
		Data:      wallet,
		Success:   true,
		Timestamp: time.Now().Unix(),
	}
}

func (s *SignalAnalysisSession) handleGetKOLAnalysis(data map[string]interface{}) *SignalAnalysisResponse {
	handle, ok := data["handle"].(string)
	if !ok || handle == "" {
		return &SignalAnalysisResponse{
			Type:      "error",
			Action:    "get_kol_analysis",
			Success:   false,
			Error:     "handle is required",
			Timestamp: time.Now().Unix(),
		}
	}

	platform, _ := data["platform"].(string)

	req := &logic.KOLAnalysisReq{
		Handle:   handle,
		Platform: platform,
	}

	kol, err := s.SmartMoneyLogic.AnalyzeKOL(context.Background(), req)
	if err != nil {
		return &SignalAnalysisResponse{
			Type:      "error",
			Action:    "get_kol_analysis",
			Success:   false,
			Error:     err.Error(),
			Timestamp: time.Now().Unix(),
		}
	}

	return &SignalAnalysisResponse{
		Type:      "success",
		Action:    "get_kol_analysis",
		Data:      kol,
		Success:   true,
		Timestamp: time.Now().Unix(),
	}
}

func (s *SignalAnalysisSession) handleGenerateCopyPlan(data map[string]interface{}) *SignalAnalysisResponse {
	capital, _ := data["capital"].(float64)
	if capital <= 0 {
		capital = 10000
	}

	riskLevel, _ := data["riskLevel"].(string)
	if riskLevel == "" {
		riskLevel = "medium"
	}

	maxWallets, _ := data["maxWallets"].(float64)
	if maxWallets <= 0 {
		maxWallets = 5
	}

	req := &logic.CopyTradingPlanReq{
		Capital:    capital,
		RiskLevel:  riskLevel,
		MaxWallets: int(maxWallets),
	}

	plan, err := s.SmartMoneyLogic.GenerateCopyTradingPlan(context.Background(), req)
	if err != nil {
		return &SignalAnalysisResponse{
			Type:      "error",
			Action:    "generate_copy_plan",
			Success:   false,
			Error:     err.Error(),
			Timestamp: time.Now().Unix(),
		}
	}

	return &SignalAnalysisResponse{
		Type:      "success",
		Action:    "generate_copy_plan",
		Data:      plan,
		Success:   true,
		Timestamp: time.Now().Unix(),
	}
}

func (s *SignalAnalysisSession) handleGetSignalRelations(data map[string]interface{}) *SignalAnalysisResponse {
	signalID, ok := data["signalId"].(string)
	if !ok || signalID == "" {
		return &SignalAnalysisResponse{
			Type:      "error",
			Action:    "get_signal_relations",
			Success:   false,
			Error:     "signalId is required",
			Timestamp: time.Now().Unix(),
		}
	}

	req := &logic.SignalKOLRelationReq{SignalID: signalID}

	relations, err := s.SmartMoneyLogic.GetSignalRelations(context.Background(), req)
	if err != nil {
		return &SignalAnalysisResponse{
			Type:      "error",
			Action:    "get_signal_relations",
			Success:   false,
			Error:     err.Error(),
			Timestamp: time.Now().Unix(),
		}
	}

	return &SignalAnalysisResponse{
		Type:      "success",
		Action:    "get_signal_relations",
		Data:      relations,
		Success:   true,
		Timestamp: time.Now().Unix(),
	}
}

func (s *SignalAnalysisSession) handleListSignals(data map[string]interface{}) *SignalAnalysisResponse {
	page := 1
	count := 20

	if p, ok := data["page"].(float64); ok {
		page = int(p)
	}
	if c, ok := data["count"].(float64); ok {
		count = int(c)
	}

	req := logic.SignalListReq{
		Page:  page,
		Count: count,
	}

	if tokenAddress, ok := data["tokenAddress"].(string); ok {
		req.TokenAddress = tokenAddress
	}
	if chain, ok := data["chain"].(string); ok {
		req.Chain = chain
	}

	signals, total, err := s.Logic.ListSignals(context.Background(), req)
	if err != nil {
		return &SignalAnalysisResponse{
			Type:      "error",
			Action:    "list_signals",
			Success:   false,
			Error:     err.Error(),
			Timestamp: time.Now().Unix(),
		}
	}

	return &SignalAnalysisResponse{
		Type:   "success",
		Action: "list_signals",
		Data: map[string]interface{}{
			"list":  signals,
			"count": total,
		},
		Success:   true,
		Timestamp: time.Now().Unix(),
	}
}

func (s *SignalAnalysisSession) handleListBacktestConfigs(data map[string]interface{}) *SignalAnalysisResponse {
	page := int64(1)
	count := int64(20)

	if p, ok := data["page"].(float64); ok {
		page = int64(p)
	}
	if c, ok := data["count"].(float64); ok {
		count = int64(c)
	}

	configs, total, err := s.Logic.ListConfigs(context.Background(), page, count)
	if err != nil {
		return &SignalAnalysisResponse{
			Type:      "error",
			Action:    "list_backtest_configs",
			Success:   false,
			Error:     err.Error(),
			Timestamp: time.Now().Unix(),
		}
	}

	return &SignalAnalysisResponse{
		Type:   "success",
		Action: "list_backtest_configs",
		Data: map[string]interface{}{
			"list":  configs,
			"count": total,
		},
		Success:   true,
		Timestamp: time.Now().Unix(),
	}
}

func (s *SignalAnalysisSession) handleCreateBacktestConfig(data map[string]interface{}) *SignalAnalysisResponse {
	name, _ := data["name"].(string)
	if name == "" {
		name = "Default Strategy"
	}

	strategyType, _ := data["strategyType"].(string)
	if strategyType == "" {
		strategyType = "fixed_sl_tp"
	}

	stopLossPercent := 10.0
	if v, ok := data["stopLossPercent"].(float64); ok && v > 0 {
		stopLossPercent = v
	}

	takeProfitPercent := 50.0
	if v, ok := data["takeProfitPercent"].(float64); ok && v > 0 {
		takeProfitPercent = v
	}

	maxHoldTime := int64(86400)
	if v, ok := data["maxHoldTime"].(float64); ok && v > 0 {
		maxHoldTime = int64(v)
	}

	req := &logic.CreateBacktestConfigReq{
		Name:              name,
		StrategyType:      strategyType,
		StopLossPercent:   stopLossPercent,
		TakeProfitPercent: takeProfitPercent,
		MaxHoldTime:       maxHoldTime,
		PositionSizeType:  "percent",
		PositionSizeValue: 10.0,
	}

	if v, ok := data["trailingStopPercent"].(float64); ok {
		req.TrailingStopPercent = v
	}
	if v, ok := data["trailingActivationPercent"].(float64); ok {
		req.TrailingActivationPercent = v
	}
	if v, ok := data["positionSizeType"].(string); ok {
		req.PositionSizeType = v
	}
	if v, ok := data["positionSizeValue"].(float64); ok {
		req.PositionSizeValue = v
	}

	config, err := s.Logic.CreateConfig(context.Background(), req)
	if err != nil {
		return &SignalAnalysisResponse{
			Type:      "error",
			Action:    "create_backtest_config",
			Success:   false,
			Error:     err.Error(),
			Timestamp: time.Now().Unix(),
		}
	}

	return &SignalAnalysisResponse{
		Type:      "success",
		Action:    "create_backtest_config",
		Data:      config,
		Success:   true,
		Timestamp: time.Now().Unix(),
	}
}

func (s *SignalAnalysisSession) handleGetBacktestResult(data map[string]interface{}) *SignalAnalysisResponse {
	resultID, ok := data["resultId"].(string)
	if !ok || resultID == "" {
		return &SignalAnalysisResponse{
			Type:      "error",
			Action:    "get_backtest_result",
			Success:   false,
			Error:     "resultId is required",
			Timestamp: time.Now().Unix(),
		}
	}

	result, err := s.Logic.GetResult(context.Background(), resultID)
	if err != nil {
		return &SignalAnalysisResponse{
			Type:      "error",
			Action:    "get_backtest_result",
			Success:   false,
			Error:     err.Error(),
			Timestamp: time.Now().Unix(),
		}
	}

	return &SignalAnalysisResponse{
		Type:      "success",
		Action:    "get_backtest_result",
		Data:      result,
		Success:   true,
		Timestamp: time.Now().Unix(),
	}
}

func (s *SignalAnalysisSession) sendResponse(resp *SignalAnalysisResponse) {
	s.mu.RLock()
	conn := s.Conn
	s.mu.RUnlock()

	if conn == nil {
		return
	}

	data, err := json.Marshal(resp)
	if err != nil {
		return
	}

	conn.WriteMessage(websocket.TextMessage, data)
}

func (s *SignalAnalysisSession) keepAlive(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.mu.RLock()
			lastActivity := s.LastActivity
			s.mu.RUnlock()

			if time.Since(lastActivity) > 5*time.Minute {
				s.sendResponse(&SignalAnalysisResponse{
					Type:      "system",
					Action:    "inactive_warning",
					Data:      map[string]string{"message": "Session will be closed due to inactivity"},
					Success:   true,
					Timestamp: time.Now().Unix(),
				})
			}
		}
	}
}
