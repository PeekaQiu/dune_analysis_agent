package api

import (
	"AIWorkHelper/internal/svc"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine, svcCtx *svc.ServiceContext) {
	userHandler := NewUserHandler(svcCtx)
	userHandler.RegisterRoutes(r)

	departmentHandler := NewDepartmentHandler(svcCtx)
	departmentHandler.RegisterRoutes(r)

	todoHandler := NewTodoHandler(svcCtx)
	todoHandler.RegisterRoutes(r)

	approvalHandler := NewApprovalHandler(svcCtx)
	approvalHandler.RegisterRoutes(r)

	chatHandler := NewChatHandler(svcCtx)
	chatHandler.RegisterRoutes(r)

	groupHandler := NewGroupHandler(svcCtx)
	groupHandler.RegisterRoutes(r)

	uploadHandler := NewUploadHandler(svcCtx)
	uploadHandler.RegisterRoutes(r)

	backtestHandler := NewBacktestHandler(svcCtx)
	backtestHandler.RegisterRoutes(r)

	smartMoneyHandler := NewSmartMoneyHandler(svcCtx)
	smartMoneyHandler.RegisterRoutes(r)
}
