// Package logic 提供聊天相关的业务逻辑处理
package logic

import (
	"AIWorkHelper/internal/domain"
	"AIWorkHelper/internal/model"
	"AIWorkHelper/internal/svc"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"sort"
	"time"
)

// Chat 聊天业务逻辑接口，定义私聊和群聊的处理方法
type Chat interface {
	PrivateChat(ctx context.Context, req *domain.Message) error                    // 处理私聊消息
	GroupChat(ctx context.Context, req *domain.Message) (uids []string, err error) // 处理群聊消息
}

// chat 聊天业务逻辑实现结构体
type chat struct {
	svc *svc.ServiceContext // 服务上下文，包含数据库连接等依赖
}

// NewChat 创建聊天业务逻辑实例
func NewChat(svc *svc.ServiceContext) Chat {
	return &chat{
		svc: svc,
	}
}

// PrivateChat 处理私聊消息，将消息保存到数据库
func (l *chat) PrivateChat(ctx context.Context, req *domain.Message) error {
	// 调用通用的聊天日志保存方法
	return l.chatlog(ctx, req)
}

// GroupChat 处理群聊消息，将消息保存到数据库
func (l *chat) GroupChat(ctx context.Context, req *domain.Message) (uids []string, err error) {
	// 群聊的会话ID固定为"all"
	req.ConversationId = "all"

	// 保存群聊消息到数据库
	if err := l.chatlog(ctx, req); err != nil {
		return nil, err
	}

	// 返回空的用户ID列表（当前实现不需要返回特定用户列表）
	return nil, err
}

// chatlog 通用的聊天消息保存方法，将消息记录到数据库
func (l *chat) chatlog(ctx context.Context, req *domain.Message) error {
	sendId := req.SendId

	// 构建聊天日志数据模型
	chatlog := model.ChatLog{
		ConversationId: req.ConversationId,           // 会话ID
		SendId:         sendId,                       // 发送者ID
		RecvId:         req.RecvId,                   // 接收者ID
		ChatType:       model.ChatType(req.ChatType), // 聊天类型（1=群聊，2=私聊）
		MsgContent:     req.Content,                  // 消息内容
		SendTime:       time.Now().Unix(),            // 发送时间戳
	}

	// 如果没有指定会话ID，则为私聊生成唯一的会话ID
	if chatlog.ConversationId == "" {
		chatlog.ConversationId = GenerateUniqueID(sendId, req.RecvId)
	}

	// 将聊天记录保存到数据库
	return l.svc.ChatLogModel.Insert(ctx, &chatlog)
}

// GenerateUniqueID 根据传递的两个字符串 ID 生成唯一的 ID
func GenerateUniqueID(id1, id2 string) string {
	// 将两个 ID 放入切片中
	ids := []string{id1, id2}

	// 对 IDs 切片进行排序
	sort.Strings(ids)

	// 将排序后的 ID 组合起来
	combined := ids[0] + ids[1]

	// 创建 SHA-256 哈希对象
	hasher := sha256.New()

	// 写入合并后的字符串
	hasher.Write([]byte(combined))

	// 计算哈希值
	hash := hasher.Sum(nil)

	// 返回哈希值的十六进制字符串表示
	return base64.RawStdEncoding.EncodeToString(hash)[:22] // 可以选择更短的长度
}
