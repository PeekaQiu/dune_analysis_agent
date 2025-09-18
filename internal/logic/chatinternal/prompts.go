package chatinternal

const (
	BASE_PROMPAT_TEMPLATE = `Current conversation:
{{.history}}\n\n`

	OUT_PROMPT_TEMPLATE = `<< instructions >>
- Your response should follow the JSON format.
- Your response should have the following structure: {"chatType": {{.chatType}}, "data": {{.data}} }
- "chatType" this is a fixed output`
)
