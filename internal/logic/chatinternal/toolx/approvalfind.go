/**
 * @author: 公众号：IT杨秀才
 * @doc:后端，AI知识进阶，后端面试场景题大全：https://golangstar.cn/
 */
package toolx

import (
	"AIWorkHelper/internal/domain"
	"AIWorkHelper/internal/svc"
	"AIWorkHelper/pkg/curl"
	"AIWorkHelper/pkg/langchain/outputparserx"
	"AIWorkHelper/pkg/token"
	"context"
	"github.com/tmc/langchaingo/callbacks"
)

type ApprovalFind struct {
	svc          *svc.ServiceContext
	Callback     callbacks.Handler
	outputparser outputparserx.Structured
}

func NewApprovalFind(svc *svc.ServiceContext) *ApprovalFind {
	return &ApprovalFind{
		svc:      svc,
		Callback: svc.Callbacks,
		outputparser: outputparserx.NewStructured([]outputparserx.ResponseSchema{
			{
				Name:        "type",
				Description: "approval type; enum : 0. General, 1. Leave, 2. Card replacement, 3. Go out, 4. Reimbursement, 5. Payment, 6. Purchase, 7. Collection; number to be completed",
				Type:        "int",
			}, {
				Name:        "id",
				Description: "approval id",
			}, {
				Name:        "status",
				Description: "approval status; enum : 0. No beginning, 1. In progress 2. Done-Passed, 3. Revocation, 4. refused; number to be completed",
			}, {
				Name:        "createId",
				Description: "id of creator",
			},
		}),
	}
}

func (a *ApprovalFind) Name() string {
	return "approval_find"
}

func (a *ApprovalFind) Description() string {
	return `
	a approval find interface.
	use when you need to find, query, search or list approvals.
	use when user asks: "我的审批", "查询审批", "有哪些审批", "审批单", "find my approvals", "审批进度", "审批状态", etc.
	If user doesn't provide specific conditions (id, type, status, createId), query all approvals of current user by leaving those fields empty.
	If the condition is null, return {}
	keep Chinese output.
` + a.outputparser.GetFormatInstructions()
}

func (a *ApprovalFind) Call(ctx context.Context, input string) (string, error) {
	if a.Callback != nil {
		a.Callback.HandleText(ctx, "approval find start input : "+input)
	}

	out, err := a.outputparser.Parse(input)
	if err != nil {
		return "", err
	}

	data := out.(map[string]any)
	if data == nil {
		data = make(map[string]any)
	}
	// AI查询时默认查询当前用户提交的审批（Type=1表示"我提交的"）
	// 设置 type=1 和 userId=当前用户ID
	data["type"] = 1                   // 查询"我提交的"审批
	data["userId"] = token.GetUId(ctx) // 当前用户ID

	// 设置查询数量限制，避免返回过多数据
	if data["count"] == nil {
		data["count"] = 10
	}

	res, err := curl.GetRequest(token.GetTokenStr(ctx), a.svc.Config.Host+"/v1/approval/list", data)
	if err != nil {
		return "", err
	}

	if a.Callback != nil {
		a.Callback.HandleText(ctx, "approval find end data : "+string(res))
	}

	return ResParser(res, domain.ApprovalFind, nil)
}
