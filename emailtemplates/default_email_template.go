package emailtemplates

import (
	_ "embed"
	"strings"

	"github.com/domesama/notification/model"
)

//go:embed default_email_template.html
var defaultEmailTemplate string

func GenerateDefaultEmailPage(payload model.CommonNotificationPayload) string {
	html := defaultEmailTemplate

	html = strings.ReplaceAll(html, "{{title}}", payload.Title)
	html = strings.ReplaceAll(html, "{{body}}", payload.Body)

	return html
}
