package httpapi

import (
	"github.com/gin-gonic/gin"
	"github.com/mingzaily/mailwake/internal/content"
	"github.com/mingzaily/mailwake/internal/fault"
	"github.com/mingzaily/mailwake/internal/settings"
)

type codeRuleHandlers struct{ runtime CodeRuleRuntime }

func (h codeRuleHandlers) Get(c *gin.Context) { c.JSON(200, h.runtime.CodeRules()) }

func (h codeRuleHandlers) Update(c *gin.Context) {
	var input struct {
		Revision *int64 `json:"revision"`
		content.CodeRules
	}
	if !decodeRequest(c, &input) {
		return
	}
	// A partial body would silently erase the omitted rules.
	if input.Revision == nil || *input.Revision < 0 || input.Keywords == nil || input.Senders == nil {
		respondError(c, 400, fault.New("request_invalid"))
		return
	}
	saved, err := h.runtime.UpdateCodeRules(c.Request.Context(), settings.CodeRules{Revision: *input.Revision, CodeRules: input.CodeRules})
	if err != nil {
		respondFault(c, err)
		return
	}
	c.JSON(200, saved)
}

func (h codeRuleHandlers) Test(c *gin.Context) {
	var input struct {
		content.CodeRules
		Sender  string `json:"sender"`
		Subject string `json:"subject"`
		Text    string `json:"text"`
	}
	if !decodeRequest(c, &input) {
		return
	}
	match, err := h.runtime.TestCodeRules(input.CodeRules, input.Sender, input.Subject, input.Text)
	if err != nil {
		respondFault(c, err)
		return
	}
	c.JSON(200, match)
}
