package stub

import (
	"fmt"

	"github.com/domesama/notification/model"
)

func CreateChatMessages(
	sender string,
	receiver string,
	msgContent ...string) []model.ChatMessage {
	res := make([]model.ChatMessage, len(msgContent))
	for i, currentMsgContent := range msgContent {

		chatMessage := model.ChatMessage{
			MessageID:  fmt.Sprintf("message_id_%d", i),
			Content:    currentMsgContent,
			SenderID:   sender,
			ReceiverID: receiver,
		}

		res[i] = chatMessage
	}

	return res
}
