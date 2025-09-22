package chatinternal

import (
	"AIWorkHelper/internal/logic/toolx"
	"AIWorkHelper/internal/svc"
	"AIWorkHelper/pkg/langchain"
	"context"
	"github.com/tmc/langchaingo/agents"
	"github.com/tmc/langchaingo/chains"
	"github.com/tmc/langchaingo/tools"
	"strings"
)

// TodoHandle 待办事项处理器，负责处理AI待办相关请求
type TodoHandle struct {
	svc        *svc.ServiceContext // 服务上下文
	agentChain chains.Chain        // AI代理链，包含待办工具
}

// NewTodoHandle 创建待办事项处理器实例
func NewTodoHandle(svc *svc.ServiceContext) *TodoHandle {
	return &TodoHandle{
		svc: svc,
		// 创建包含待办工具的AI代理
		agentChain: agents.NewExecutor(agents.NewOneShotAgent(svc.LLMs, []tools.Tool{
			toolx.NewTodoAdd(svc),  // 待办创建工具
			toolx.NewTodoFind(svc), // 待办查询工具
		})),
	}
}

// Name 返回处理器名称，用于路由识别
func (t *TodoHandle) Name() string {
	return "todo"
}

// Description 返回处理器描述，帮助AI理解何时使用此处理器
func (t *TodoHandle) Description() string {
	return "suitable for todo processing, such as todo creation, query, modification, dele tion, etc"
}

// Chains 返回处理链，使用转换链包装代理输出
func (t *TodoHandle) Chains() chains.Chain {
	return chains.NewTransform(t.transform, nil, nil)
}

// transform 转换代理输出，提取JSON代码块前的文本内容
func (t *TodoHandle) transform(ctx context.Context, inputs map[string]any,
	opts ...chains.ChainCallOption) (map[string]any, error) {

	// 调用AI代理链处理输入
	outPut, err := t.agentChain.Call(ctx, inputs, opts...)
	if err != nil {
		return nil, err
	}

	// 提取输出内容
	v, ok := outPut["output"]
	if !ok {
		return outPut, nil
	}

	text := v.(string)

	// 查找JSON代码块开始标记
	withoutJSONStart := strings.Split(text, "```json")
	if !(len(withoutJSONStart) > 1) {
		// 没有JSON代码块，直接返回原文本
		return map[string]any{
			langchain.OutPut: v,
		}, err
	}

	// 查找JSON代码块结束标记
	withoutJSONEnd := strings.Split(withoutJSONStart[1], "```")
	if len(withoutJSONEnd) < 1 {
		// 没有结束标记，返回原文本
		return map[string]any{
			langchain.OutPut: v,
		}, err
	}

	// 返回JSON代码块前的文本内容
	return map[string]any{
		langchain.OutPut: withoutJSONStart[0],
	}, nil

}
