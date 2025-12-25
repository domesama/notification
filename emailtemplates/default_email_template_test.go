package emailtemplates

import (
	_ "embed"
	"testing"

	"github.com/domesama/notification/model"
	"github.com/stretchr/testify/assert"
)

//go:embed testdata/expected_default_notification.html
var expectedBasicNotificationHTML string

func TestGenerateDefaultEmailPage(t *testing.T) {
	payload := model.CommonNotificationPayload{
		SenderID:   "sender-1",
		ReceiverID: "receiver-1",
		Title:      "You've got a new chat message from Mr.A",
		Body:       "Lorem ipsum dolor sit amet, consectetur adipiscing elit. Etiam in tincidunt orci, in viverra nibh. Curabitur quis sem non ligula porttitor gravida. Sed eu quam at metus rutrum vehicula. Ut nec sollicitudin nibh. Praesent sagittis tortor ac lacus sollicitudin, eget auctor odio finibus. Proin hendrerit, neque nec aliquet ultricies, metus urna semper augue, vitae vestibulum magna neque quis ex. Aliquam rutrum eget odio ac bibendum. Nam pharetra justo a tellus lacinia, at fringilla mauris blandit. Duis at bibendum enim. Praesent in condimentum mauris. Donec facilisis interdum tincidunt. Ut a efficitur ligula. Maecenas tincidunt malesuada nisl at rhoncus. Donec vel ullamcorper orci.",
	}

	actual := GenerateDefaultEmailPage(payload)

	assert.Equal(t, expectedBasicNotificationHTML, actual)
}
