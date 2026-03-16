package api

import (
	"AIWorkHelper/internal/handler"
	"AIWorkHelper/internal/logic"
	"AIWorkHelper/internal/svc"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type SmartMoneyHandler struct {
	svcCtx *svc.ServiceContext
	logic  *logic.SmartMoneyLogic
}

func NewSmartMoneyHandler(svcCtx *svc.ServiceContext) *SmartMoneyHandler {
	return &SmartMoneyHandler{
		svcCtx: svcCtx,
		logic:  logic.NewSmartMoneyLogic(svcCtx),
	}
}

func (h *SmartMoneyHandler) RegisterRoutes(r *gin.Engine) {
	api := r.Group("/api/smartmoney")
	{
		api.POST("/wallet/analyze", h.AnalyzeWallet)
		api.POST("/kol/analyze", h.AnalyzeKOL)
		api.GET("/wallets/ranking", h.GetWalletRanking)
		api.GET("/kols/ranking", h.GetKOLRanking)
		api.GET("/signal/relations", h.GetSignalRelations)
		api.POST("/copyplan", h.GenerateCopyTradingPlan)
		api.POST("/sync", h.SyncData)
	}
}

func (h *SmartMoneyHandler) AnalyzeWallet(c *gin.Context) {
	var req logic.WalletAnalysisReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, handler.Error(err))
		return
	}

	resp, err := h.logic.AnalyzeWallet(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, handler.Error(err))
		return
	}

	c.JSON(http.StatusOK, handler.Success(resp))
}

func (h *SmartMoneyHandler) AnalyzeKOL(c *gin.Context) {
	var req logic.KOLAnalysisReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, handler.Error(err))
		return
	}

	resp, err := h.logic.AnalyzeKOL(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, handler.Error(err))
		return
	}

	c.JSON(http.StatusOK, handler.Success(resp))
}

func (h *SmartMoneyHandler) GetWalletRanking(c *gin.Context) {
	req := logic.WalletRankingReq{
		SortBy: c.DefaultQuery("sortBy", "winRate"),
		Order:  c.DefaultQuery("order", "desc"),
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	count, _ := strconv.Atoi(c.DefaultQuery("count", "20"))
	req.Page = page
	req.Count = count

	if req.Page <= 0 {
		req.Page = 1
	}
	if req.Count <= 0 || req.Count > 100 {
		req.Count = 20
	}

	resp, err := h.logic.GetWalletRanking(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, handler.Error(err))
		return
	}

	c.JSON(http.StatusOK, handler.SuccessWithTotal(resp.List, resp.Count))
}

func (h *SmartMoneyHandler) GetKOLRanking(c *gin.Context) {
	req := logic.KOLRankingReq{
		SortBy: c.DefaultQuery("sortBy", "successRate"),
		Order:  c.DefaultQuery("order", "desc"),
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	count, _ := strconv.Atoi(c.DefaultQuery("count", "20"))
	req.Page = page
	req.Count = count

	if req.Page <= 0 {
		req.Page = 1
	}
	if req.Count <= 0 || req.Count > 100 {
		req.Count = 20
	}

	resp, err := h.logic.GetKOLRanking(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, handler.Error(err))
		return
	}

	c.JSON(http.StatusOK, handler.SuccessWithTotal(resp.List, resp.Count))
}

func (h *SmartMoneyHandler) GetSignalRelations(c *gin.Context) {
	signalID := c.Query("signalId")
	if signalID == "" {
		c.JSON(http.StatusBadRequest, handler.ErrorString("signalId is required"))
		return
	}

	req := &logic.SignalKOLRelationReq{SignalID: signalID}
	resp, err := h.logic.GetSignalRelations(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, handler.Error(err))
		return
	}

	c.JSON(http.StatusOK, handler.Success(resp))
}

func (h *SmartMoneyHandler) GenerateCopyTradingPlan(c *gin.Context) {
	var req logic.CopyTradingPlanReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, handler.Error(err))
		return
	}

	if req.Capital <= 0 {
		req.Capital = 10000
	}
	if req.MaxWallets <= 0 || req.MaxWallets > 20 {
		req.MaxWallets = 5
	}
	if req.RiskLevel == "" {
		req.RiskLevel = "medium"
	}

	resp, err := h.logic.GenerateCopyTradingPlan(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, handler.Error(err))
		return
	}

	c.JSON(http.StatusOK, handler.Success(resp))
}

func (h *SmartMoneyHandler) SyncData(c *gin.Context) {
	go func() {
		err := h.logic.SyncSignalsFromSources(c.Request.Context())
		if err != nil {
			return
		}
	}()

	c.JSON(http.StatusOK, handler.Success(map[string]string{"status": "syncing", "timestamp": time.Now().Format(time.RFC3339)}))
}
