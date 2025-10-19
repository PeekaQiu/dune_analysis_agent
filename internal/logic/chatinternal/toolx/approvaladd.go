package toolx

import (
	"AIWorkHelper/internal/logic/chatinternal/toolx/approval"
	"AIWorkHelper/internal/model"
	"AIWorkHelper/internal/svc"
	"AIWorkHelper/pkg/langchain/outputparserx"
	"context"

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
				Name: "type",
				Description: "approval type; enum : 1. General\n 2. Leave Approval\n 3. " +
					"Card replacement Approval\n 4. Go out Approval",
				Type: "int",
			}, {
				Name:        "input",
				Description: "The user's original input",
			},
		}),
	}
}

func (a *ApprovalAdd) Name() string {
	return "approval_add"
}

func (a *ApprovalAdd) Description() string {
	return `
	a approval add interface
	use when you need to create a approval.
	keep Chinese output.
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
	if v, ok := data["input"]; ok {
		input = v.(string)
	}

	input = "The company's working hours are normal working hours of 8 hours a day and 40 hours a week; Monday to Friday 9:30-11:30 13:00-18:00"

	ap, err := approval.NewApproval(a.svc, model.ApprovalType(approvalType))
	if err != nil {
		return "", err
	}

	id, err := ap.Create(ctx, input)
	if err != nil {
		return "", err
	}

	return Success + "\n created approval id : " + id, nil
}
