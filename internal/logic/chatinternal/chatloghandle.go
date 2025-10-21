package chatinternal

import (
	"AIWorkHelper/internal/domain"
	"AIWorkHelper/internal/model"
	"AIWorkHelper/internal/svc"
	"AIWorkHelper/pkg/langchain"
	"AIWorkHelper/pkg/langchain/outputparserx"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/tmc/langchaingo/chains"
	"github.com/tmc/langchaingo/prompts"
	"strings"
	"time"
)

type Task struct {
	Type    int
	Title   string
	Content string
}

type ChatLogHandle struct {
	svc    *svc.ServiceContext
	chains chains.Chain
	out    outputparserx.Structured
}

func NewChatLogHandle(svc *svc.ServiceContext) *ChatLogHandle {
	return &ChatLogHandle{
		svc:    svc,
		chains: chains.NewLLMChain(svc.LLMs, prompts.NewPromptTemplate(_defaultChatLogPrompts, []string{"input"})),
		out:    outputparserx.Structured{},
	}
}

func (c *ChatLogHandle) Name() string {
	return "chat_log"
}

func (c *ChatLogHandle) Description() string {
	return "used to summarize and analyze the content of a chat session"

}

func (c *ChatLogHandle) Chains() chains.Chain {
	return chains.NewTransform(c.transform, nil, nil)
}

func (c *ChatLogHandle) transform(ctx context.Context, inputs map[string]any,
	opts ...chains.ChainCallOption) (map[string]any, error) {
	// 从context中提取relationId参数
	var cid string
	if id := ctx.Value("relationId"); id != nil {
		cid, _ = id.(string)
	}
	if cid == "" {
		return nil, errors.New("请确定需要总结的会话对象")
	}

	// 从context中提取时间范围参数
	var startTime, endTime int64
	if st := ctx.Value("startTime"); st != nil {
		if v, ok := st.(int64); ok {
			startTime = v
		}
	}
	if et := ctx.Value("endTime"); et != nil {
		if v, ok := et.(int64); ok {
			endTime = v
		}
	}

	// 如果没有指定时间范围,使用默认值(最近24小时)
	if startTime == 0 && endTime == 0 {
		currentTime := time.Now().Unix()
		startTime = currentTime - 24*3600
		endTime = currentTime
	}

	// 清理inputs,删除所有非字符串类型的键,避免memory组件处理时出错
	for s, a := range inputs {
		if _, ok := a.(string); !ok {
			delete(inputs, s)
		}
	}

	// 查询聊天记录
	msgs, err := c.chatLog(ctx, cid, startTime, endTime)
	if err != nil {
		return nil, err
	}

	// 使用LLM进行总结 - 注意这里创建了一个新的map,只包含input键
	res, err := chains.Call(ctx, c.chains, map[string]any{
		"input": msgs,
	}, opts...)
	if err != nil {
		return nil, err
	}

	// 从LLM响应中提取文本
	text, ok := res[langchain.OutPut].(string)
	if !ok {
		return nil, chains.ErrInvalidOutputValues
	}

	// 解析JSON结果
	var data []*Task
	if err := json.Unmarshal([]byte(text), &data); err != nil {
		return nil, err
	}

	// 构建最终响应
	b, err := json.Marshal(domain.ChatResp{
		ChatType: domain.ChatLog,
		Data:     data,
	})
	if err != nil {
		return nil, err
	}

	// 返回标准格式的输出
	return map[string]any{
		langchain.OutPut: string(b),
	}, nil
}

func (c *ChatLogHandle) chatLog(ctx context.Context, cid string, startTime, endTime int64) (string, error) {
	list, err := c.svc.ChatLogModel.ListBySendTime(ctx, cid, startTime, endTime)
	if err != nil {
		return "", err
	}

	// todo
	chatStr := "%s(%s): %s\n"

	var (
		res    strings.Builder
		record = make(map[string]*model.User)
	)

	for i := range list {
		var u *model.User
		if v, ok := record[list[i].SendId]; ok {
			u = v
		} else {
			t, err := c.svc.UserModel.FindOne(ctx, list[i].SendId)
			if err != nil {
				return "", err
			}

			u = t
			record[list[i].SendId] = t
		}

		res.Write([]byte(fmt.Sprintf(chatStr, u.Name, u.ID.Hex(), list[i].MsgContent)))
	}

	return res.String(), nil
}
