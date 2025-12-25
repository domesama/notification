package ittest

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/domesama/notification/outgoinghttp"
	"github.com/stretchr/testify/assert"
)

func CallNotificationAPI[T any](t *testing.T, ctx context.Context, runningPort string, route string, requestBody ...T) {

	for _, currentRequestBody := range requestBody {
		req := outgoinghttp.BuildBasicRequest(
			http.MethodPost,
			fmt.Sprintf("http://localhost%s/noti%s", runningPort, route),
			outgoinghttp.WithAdditionalBody(currentRequestBody),
		)

		client := &http.Client{}
		_, statusCode, err := outgoinghttp.CallHTTP[any](ctx, client, req)

		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, statusCode)
	}
}
