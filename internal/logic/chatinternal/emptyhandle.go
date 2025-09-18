/**
 * @author: dn-jinmin/dn-jinmin
 * @doc:
 */

package chatinternal

import (
	"AIWorkHelper/internal/domain"
	"AIWorkHelper/internal/svc"
	"AIWorkHelper/pkg/langchain"
	"fmt"
	"github.com/tmc/langchaingo/chains"
	"github.com/tmc/langchaingo/prompts"
)

type DefaultHandler struct {
	svc *svc.ServiceContext
	c   chains.Chain
}

func NewDefaultHandler(svc *svc.ServiceContext) *DefaultHandler {
	template := "you are an all-round assistant, please help me answer this question: \n\n<< input >>\n{{.input}}"

	prompt := prompts.PromptTemplate{
		Template:       BASE_PROMPAT_TEMPLATE + template + "\n\n" + OUT_PROMPT_TEMPLATE,
		InputVariables: []string{langchain.Input},
		TemplateFormat: prompts.TemplateFormatGoTemplate,
		PartialVariables: map[string]any{
			"chatType": fmt.Sprintf("%d", domain.DefaultHandler),
			"data":     "solution",
		},
	}

	return &DefaultHandler{
		svc: svc,
		c:   chains.NewLLMChain(svc.LLMs, prompt, chains.WithCallback(svc.Callbacks)),
	}
}

func (d *DefaultHandler) Name() string {
	return "default"
}

func (d *DefaultHandler) Description() string {
	return "suitable for answering multiple questions"
}

func (d *DefaultHandler) Chains() chains.Chain {
	return d.c
}
