package domain

type Message struct {
	ConversationId string `json:"conversationId"` //会话id

	RecvId string `json:"recvId"` // 接收者id
	SendId string `json:"sendId"` // 发送者id

	ChatType    int    `json:"chatType"`    // 聊天类型，群聊，私聊
	Content     string `json:"content"`     // 内容
	ContentType int    `json:"contentType"` // 内容类别，文字，图片，表情包
}
