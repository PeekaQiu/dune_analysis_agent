package chatinternal

const (
	BASE_PROMPAT_TEMPLATE = `Current conversation:
{{.history}}\n\n`

	_defaultMrklPrefix = `Today is {{.today}}.
Answer the following questions as best you can. You have access to the following tools:

{{.tool_descriptions}}` + BASE_PROMPAT_TEMPLATE

	OUT_PROMPT_TEMPLATE = `<< instructions >>
- Your response should follow the JSON format.
- Your response should have the following structure: {"chatType": {{.chatType}}, "data": {{.data}} }
- "chatType" this is a fixed output`
)
