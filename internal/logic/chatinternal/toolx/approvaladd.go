package toolx

import (
	"AIWorkHelper/internal/domain"
	"AIWorkHelper/internal/logic/chatinternal/toolx/approval"
	"AIWorkHelper/internal/model"
	"AIWorkHelper/internal/svc"
	"AIWorkHelper/pkg/curl"
	"AIWorkHelper/pkg/langchain/outputparserx"
	"AIWorkHelper/pkg/token"
	"context"
	"encoding/json"
	"fmt"

	"github.com/tmc/langchaingo/callbacks"
)

type ApprovalAdd struct {
	svc          *svc.ServiceContext
	Callback     callbacks.Handler
	outputparser outputparserx.Structured
}

func NewApprovalAdd(svc *svc.ServiceContext) *ApprovalAdd {
	return &ApprovalAdd{
		svc:      svc,
		Callback: svc.Callbacks,
		outputparser: outputparserx.NewStructured([]outputparserx.ResponseSchema{
			{
				Name:        "type",
				Description: "approval type; enum: 2=Leave Approval, 3=Card replacement Approval, 4=Go out Approval",
				Type:        "int",
			}, {
				Name:        "leaveType",
				Description: "For Leave Approval only. Leave type: 1=事假, 2=调休, 3=病假, 4=年假, 5=产假, 6=陪产假, 7=婚假, 8=丧假, 9=哺乳假",
				Type:        "int",
			}, {
				Name:        "startTime",
				Description: "For Leave Approval. Start time Unix timestamp in seconds. You MUST use time_parser tool result here.",
				Type:        "int64",
			}, {
				Name:        "endTime",
				Description: "For Leave Approval. End time Unix timestamp in seconds. You MUST use time_parser tool result here.",
				Type:        "int64",
			}, {
				Name:        "reason",
				Description: "Reason for approval. Extract from user input.",
			}, {
				Name:        "timeType",
				Description: "For Leave Approval. Duration type: 1=小时(Hours), 2=天(Days). Calculate from time difference.",
				Type:        "int",
			},
		}),
	}
}

func (a *ApprovalAdd) Name() string {
	return "approval_add"
}

func (a *ApprovalAdd) Description() string {
	return `
	An approval creation interface.

	IMPORTANT - Before calling this tool, you MUST:
	1. Use time_parser tool to convert ALL time expressions to Unix timestamps
	2. Identify the leave type from user's description
	3. Extract all required information

	If any required information is MISSING or UNCLEAR:
	- DO NOT call this tool yet
	- Ask the user politely in Chinese to provide the missing information
	- Be specific about what information is needed
	- Wait for user's response, then call time_parser (if needed) and this tool

	For Leave Approval (type=2), required fields:
	- Start time (开始时间) - use time_parser tool result
	- End time (结束时间) - use time_parser tool result
	- Leave type (请假类型): 1=事假, 2=调休, 3=病假, 4=年假, 5=产假, 6=陪产假, 7=婚假, 8=丧假, 9=哺乳假
	- Reason (原因)

	Only call this tool after ALL information is collected and timestamps are obtained from time_parser tool.
	Keep Chinese output.
` + a.outputparser.GetFormatInstructions()
}

func (a *ApprovalAdd) Call(ctx context.Context, input string) (string, error) {
	if a.Callback != nil {
		a.Callback.HandleText(ctx, "approval add start input : "+input)
	}

	out, err := a.outputparser.Parse(input)
	if err != nil {
		return "", err
	}
	data := out.(map[string]any)

	var approvalType float64
	if t, ok := data["type"]; ok {
		approvalType = t.(float64)
	}

	// 如果是请假审批，直接使用AI提取的结构化数据
	if model.ApprovalType(approvalType) == model.LeaveApproval {
		return a.createLeaveApproval(ctx, data)
	}

	// 其他类型的审批保持原有逻辑
	ap, err := approval.NewApproval(a.svc, model.ApprovalType(approvalType))
	if err != nil {
		return "", err
	}

	// 构造input（对于非请假审批）
	userInput := ""
	if v, ok := data["reason"]; ok {
		userInput = v.(string)
	}

	id, err := ap.Create(ctx, userInput)
	if err != nil {
		return "", err
	}

	return Success + "\ncreated approval id : " + id, nil
}

// createLeaveApproval 直接创建请假审批，绕过LLMChain
func (a *ApprovalAdd) createLeaveApproval(ctx context.Context, data map[string]any) (string, error) {
	// 提取AI已经解析好的数据
	var leaveData domain.Leave

	fmt.Printf("[DEBUG] 收到的数据: %+v\n", data)

	if v, ok := data["leaveType"]; ok {
		if val, ok := v.(float64); ok {
			leaveData.Type = int(val)
			fmt.Printf("[DEBUG] 请假类型: %d\n", leaveData.Type)
		}
	}
	if v, ok := data["startTime"]; ok {
		if val, ok := v.(float64); ok {
			leaveData.StartTime = int64(val)
			fmt.Printf("[DEBUG] 开始时间: %d\n", leaveData.StartTime)
		}
	}
	if v, ok := data["endTime"]; ok {
		if val, ok := v.(float64); ok {
			leaveData.EndTime = int64(val)
			fmt.Printf("[DEBUG] 结束时间: %d\n", leaveData.EndTime)
		}
	}
	if v, ok := data["reason"]; ok {
		if val, ok := v.(string); ok {
			leaveData.Reason = val
			fmt.Printf("[DEBUG] 请假原因: %s\n", leaveData.Reason)
		}
	}
	if v, ok := data["timeType"]; ok {
		if val, ok := v.(float64); ok {
			leaveData.TimeType = int(val)
			fmt.Printf("[DEBUG] 时长类型: %d\n", leaveData.TimeType)
		}
	}

	// 构造审批请求
	req := domain.Approval{
		Type:  int(model.LeaveApproval),
		Leave: &leaveData,
	}

	fmt.Printf("[DEBUG] 完整审批数据: %+v\n", req)
	fmt.Printf("[DEBUG] Leave详情: Type=%d, StartTime=%d, EndTime=%d, Reason=%s, TimeType=%d\n",
		leaveData.Type, leaveData.StartTime, leaveData.EndTime, leaveData.Reason, leaveData.TimeType)

	// 直接调用API创建审批
	addRes, err := curl.PostRequest(token.GetTokenStr(ctx), a.svc.Config.Host+"/v1/approval", req)
	if err != nil {
		return "", fmt.Errorf("failed to create approval: %w", err)
	}

	fmt.Printf("[DEBUG] API响应: %s\n", string(addRes))

	var idResp domain.IdRespInfo
	if err := json.Unmarshal(addRes, &idResp); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}

	return Success + "\ncreated approval id : " + idResp.Data.Id, nil
}
