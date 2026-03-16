package api

import (
	"AIWorkHelper/internal/handler"
	"AIWorkHelper/internal/logic"
	"AIWorkHelper/internal/svc"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type BacktestHandler struct {
	svcCtx *svc.ServiceContext
	logic  *logic.BacktestLogic
}

func NewBacktestHandler(svcCtx *svc.ServiceContext) *BacktestHandler {
	return &BacktestHandler{
		svcCtx: svcCtx,
		logic:  logic.NewBacktestLogic(svcCtx),
	}
}

func (h *BacktestHandler) RegisterRoutes(r *gin.Engine) {
	api := r.Group("/api/backtest")
	{
		api.POST("/config", h.CreateConfig)
		api.GET("/config/:id", h.GetConfig)
		api.GET("/configs", h.ListConfigs)
		api.POST("/run", h.RunBacktest)
		api.GET("/result/:id", h.GetResult)
		api.GET("/results", h.ListResults)
		api.GET("/signals", h.ListSignals)
	}
}

func (h *BacktestHandler) CreateConfig(c *gin.Context) {
	var req logic.CreateBacktestConfigReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, handler.Error(err))
		return
	}

	resp, err := h.logic.CreateConfig(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, handler.Error(err))
		return
	}

	c.JSON(http.StatusOK, handler.Success(resp))
}

func (h *BacktestHandler) GetConfig(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, handler.ErrorString("id is required"))
		return
	}

	resp, err := h.logic.GetConfig(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, handler.Error(err))
		return
	}

	c.JSON(http.StatusOK, handler.Success(resp))
}

func (h *BacktestHandler) ListConfigs(c *gin.Context) {
	page, _ := strconv.ParseInt(c.Query("page"), 10, 64)
	count, _ := strconv.ParseInt(c.Query("count"), 10, 64)
	if page <= 0 {
		page = 1
	}
	if count <= 0 || count > 100 {
		count = 20
	}

	list, total, err := h.logic.ListConfigs(c.Request.Context(), page, count)
	if err != nil {
		c.JSON(http.StatusInternalServerError, handler.Error(err))
		return
	}

	c.JSON(http.StatusOK, handler.SuccessWithTotal(list, total))
}

func (h *BacktestHandler) RunBacktest(c *gin.Context) {
	var req logic.RunBacktestReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, handler.Error(err))
		return
	}

	resp, err := h.logic.RunBacktest(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, handler.Error(err))
		return
	}

	c.JSON(http.StatusOK, handler.Success(resp))
}

func (h *BacktestHandler) GetResult(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, handler.ErrorString("id is required"))
		return
	}

	resp, err := h.logic.GetResult(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, handler.Error(err))
		return
	}

	c.JSON(http.StatusOK, handler.Success(resp))
}

func (h *BacktestHandler) ListResults(c *gin.Context) {
	configID := c.Query("configId")
	if configID == "" {
		c.JSON(http.StatusBadRequest, handler.ErrorString("configId is required"))
		return
	}

	page, _ := strconv.ParseInt(c.Query("page"), 10, 64)
	count, _ := strconv.ParseInt(c.Query("count"), 10, 64)
	if page <= 0 {
		page = 1
	}
	if count <= 0 || count > 100 {
		count = 20
	}

	list, total, err := h.logic.ListResults(c.Request.Context(), configID, page, count)
	if err != nil {
		c.JSON(http.StatusInternalServerError, handler.Error(err))
		return
	}

	c.JSON(http.StatusOK, handler.SuccessWithTotal(list, total))
}

func (h *BacktestHandler) ListSignals(c *gin.Context) {
	var req logic.SignalListReq
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, handler.Error(err))
		return
	}

	if req.Page <= 0 {
		req.Page = 1
	}
	if req.Count <= 0 || req.Count > 100 {
		req.Count = 20
	}

	list, total, err := h.logic.ListSignals(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, handler.Error(err))
		return
	}

	c.JSON(http.StatusOK, handler.SuccessWithTotal(list, total))
}
