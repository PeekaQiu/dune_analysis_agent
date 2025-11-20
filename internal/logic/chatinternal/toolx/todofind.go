/**
 * @author: 公众号：IT杨秀才
 * @doc:后端，AI知识进阶，后端面试场景题大全：https://golangstar.cn/
 */
/**
 * @author: dn-jinmin/dn-jinmin
 * @doc:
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

// TodoFind 待办事项查询工具，实现AI代理的待办查找功能
type TodoFind struct {
	svc          *svc.ServiceContext      // 服务上下文
	callback     callbacks.Handler        // 回调处理器，用于记录执行日志
	outputparser outputparserx.Structured // 结构化输出解析器，解析AI输出为查询条件
}

// NewTodoFind 创建待办事项查询工具实例
func NewTodoFind(svc *svc.ServiceContext) *TodoFind {
	return &TodoFind{
		svc:      svc,
		callback: svc.Callbacks,
		// 配置结构化输出解析器，定义查询条件的字段格式
		outputparser: outputparserx.NewStructured([]outputparserx.ResponseSchema{
			{
				Name:        "id",
				Description: "todo id",
				Type:        "string",
			},
			{
				Name:        "startTime",
				Description: "start time, data application time stamp, such as 1720921573. none is empty",
				Type:        "int64",
			},
			{
				Name:        "endTime",
				Description: "end time, data application time stamp, such as 1720921573. none is empty",
				Type:        "int64",
			},
			{
				Name:        "userId",
				Description: "user id",
				Type:        "string",
			},
		}),
	}
}

// Name 返回工具名称，用于AI代理识别
func (t *TodoFind) Name() string {
	return "todo_find"
}

// Description 返回工具描述和使用说明，包含输出格式指令
func (t *TodoFind) Description() string {
	return `
	a todo find interface.
	use when you need to find, query, search or list todos.
	use when user asks: "我的待办", "查询待办", "有哪些待办", "待办事项", "find my todos", etc.
	If user doesn't provide specific conditions (id, startTime, endTime), query all todos by leaving those fields empty.
	If the condition is null, return {}
	keep Chinese output.` + t.outputparser.GetFormatInstructions()
}

// Call 执行待办事项查询操作
func (t *TodoFind) Call(ctx context.Context, input string) (string, error) {
	// 记录工具调用日志
	if t.callback != nil {
		t.callback.HandleText(ctx, "todo add start : "+input)
	}

	// 解析AI输入为查询条件
	out, err := t.outputparser.Parse(input)
	if err != nil {
		return "", err
	}

	// 构建查询参数
	data := out.(map[string]any)
	if data == nil {
		data = make(map[string]any)
	}
	data["userId"] = token.GetUId(ctx) // 设置当前用户ID
	data["count"] = 10                 // 设置查询数量限制
	conversionTime("startTime", data)  // 转换开始时间格式
	conversionTime("endTime", data)    // 转换结束时间格式

	// 调用API查询待办事项
	res, err := curl.GetRequest(token.GetTokenStr(ctx), t.svc.Config.Host+"/v1/todo/list", data)

	// 解析并返回查询结果
	return ResParser(res, domain.TodoFind, err)
}

// conversionTime 转换时间字段格式，将float64转换为int64
func conversionTime(filed string, data map[string]any) {
	if v, ok := data[filed]; ok {
		tmp := v.(float64)
		data[filed] = int64(tmp)
	}
}
