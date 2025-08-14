package api

import (
	"github.com/gin-gonic/gin"

	"AIWorkHelper/internal/domain"
	"AIWorkHelper/internal/logic"
	"AIWorkHelper/internal/svc"
	"AIWorkHelper/pkg/httpx"
)

// Department 部门处理器结构体
type Department struct {
	svcCtx     *svc.ServiceContext // 服务上下文
	department logic.Department    // 部门业务逻辑接口
}

// NewDepartment 创建部门处理器实例
func NewDepartment(svcCtx *svc.ServiceContext, department logic.Department) *Department {
	return &Department{
		svcCtx:     svcCtx,
		department: department,
	}
}

// InitRegister 注册部门相关路由
func (h *Department) InitRegister(engine *gin.Engine) {
	g := engine.Group("v1/dep", h.svcCtx.Jwt.Handler) // 创建部门路由组，添加JWT中间件
	g.GET("/soa", h.Soa)                              // 获取部门SOA信息
	g.GET("/:id", h.Info)                             // 获取部门详情
	g.POST("", h.Create)                              // 创建部门
	g.PUT("", h.Edit)                                 // 更新部门
	g.DELETE("/:id", h.Delete)                        // 删除部门
	g.POST("/user", h.SetDepartmentUsers)             // 设置部门用户
	g.GET("/user/:id", h.DepartmentUserInfo)          // 获取用户部门信息
}

// Soa 获取部门SOA信息处理器
func (h *Department) Soa(ctx *gin.Context) {
	res, err := h.department.Soa(ctx.Request.Context())
	if err != nil {
		httpx.FailWithErr(ctx, err)
	} else {
		httpx.OkWithData(ctx, res)
	}
}

// Info 获取部门详情处理器
func (h *Department) Info(ctx *gin.Context) {
	var req domain.IdPathReq
	if err := httpx.BindAndValidate(ctx, &req); err != nil {
		httpx.FailWithErr(ctx, err)
		return
	}

	res, err := h.department.Info(ctx.Request.Context(), &req)
	if err != nil {
		httpx.FailWithErr(ctx, err)
	} else {
		httpx.OkWithData(ctx, res)
	}
}

func (h *Department) Create(ctx *gin.Context) {
	var req domain.Department
	if err := httpx.BindAndValidate(ctx, &req); err != nil {
		httpx.FailWithErr(ctx, err)
		return
	}

	err := h.department.Create(ctx.Request.Context(), &req)
	if err != nil {
		httpx.FailWithErr(ctx, err)
	} else {
		httpx.Ok(ctx)
	}
}

func (h *Department) Edit(ctx *gin.Context) {
	var req domain.Department
	if err := httpx.BindAndValidate(ctx, &req); err != nil {
		httpx.FailWithErr(ctx, err)
		return
	}

	err := h.department.Edit(ctx.Request.Context(), &req)
	if err != nil {
		httpx.FailWithErr(ctx, err)
	} else {
		httpx.Ok(ctx)
	}
}

func (h *Department) Delete(ctx *gin.Context) {
	var req domain.IdPathReq
	if err := httpx.BindAndValidate(ctx, &req); err != nil {
		httpx.FailWithErr(ctx, err)
		return
	}

	err := h.department.Delete(ctx.Request.Context(), &req)
	if err != nil {
		httpx.FailWithErr(ctx, err)
	} else {
		httpx.Ok(ctx)
	}
}

func (h *Department) SetDepartmentUsers(ctx *gin.Context) {
	var req domain.SetDepartmentUser
	if err := httpx.BindAndValidate(ctx, &req); err != nil {
		httpx.FailWithErr(ctx, err)
		return
	}

	err := h.department.SetDepartmentUsers(ctx.Request.Context(), &req)
	if err != nil {
		httpx.FailWithErr(ctx, err)
	} else {
		httpx.Ok(ctx)
	}
}

// 获取用户的部门信息
func (h *Department) DepartmentUserInfo(ctx *gin.Context) {
	var req domain.IdPathReq
	if err := httpx.BindAndValidate(ctx, &req); err != nil {
		httpx.FailWithErr(ctx, err)
		return
	}

	res, err := h.department.DepartmentUserInfo(ctx.Request.Context(), &req)
	if err != nil {
		httpx.FailWithErr(ctx, err)
	} else {
		httpx.OkWithData(ctx, res)
	}
}
