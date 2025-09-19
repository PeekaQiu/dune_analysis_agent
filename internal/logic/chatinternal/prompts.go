package chatinternal

const (
	// BASE_PROMPAT_TEMPLATE 对话历史模板
	BASE_PROMPAT_TEMPLATE = `Current conversation:
{{.history}}\n\n`

	// OUT_PROMPT_TEMPLATE 输出格式模板，定义AI响应的JSON结构
	OUT_PROMPT_TEMPLATE = `<< instructions >>
- Your response should follow the JSON format.
- Your response should have the following structure: {"chatType": {{.chatType}}, "data": {{.data}} }
- "chatType" this is a fixed output`
)
