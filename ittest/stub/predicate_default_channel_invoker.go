package stub

import (
	"context"
	"strings"

	"github.com/domesama/notification/model"
	"github.com/domesama/notification/notichannel"
)

type (
	PredicateDefaultNotificationChannel struct {
		PushNotificationStub  []NotificationStub
		EmailNotificationStub []NotificationStub
	}

	NotificationStub struct {
		Predicates[model.CommonNotificationPayload]
		StubError error
	}
)

func ProvidePredicateDefaultChannelInvokerSet(predicateDefaultChannel *PredicateDefaultNotificationChannel) notichannel.DefaultChannelInvokerSet {
	return predicateDefaultChannel.GetDefaultChannelInvokerSet()
}

func (p *PredicateDefaultNotificationChannel) GetDefaultChannelInvokerSet() notichannel.DefaultChannelInvokerSet {
	return notichannel.DefaultChannelInvokerSet{
		notichannel.EmailChannel:            p.SendEmailNotificationAccordingToPredicates,
		notichannel.PushNotificationChannel: p.SendPushNotificationAccordingToPredicates,
	}
}

func (p *PredicateDefaultNotificationChannel) AddPushNotificationStub(stub ...NotificationStub) {
	p.PushNotificationStub = append(p.PushNotificationStub, stub...)
}

func (p *PredicateDefaultNotificationChannel) AddEmailStub(stub ...NotificationStub) {
	p.EmailNotificationStub = append(p.EmailNotificationStub, stub...)
}

func (p *PredicateDefaultNotificationChannel) SendPushNotificationAccordingToPredicates(
	ctx context.Context,
	payload model.CommonNotificationPayload) (err error) {

	for _, stub := range p.PushNotificationStub {
		if stub.IsSatisfied(ctx, payload) {
			return stub.StubError
		}
	}

	return nil
}

func (p *PredicateDefaultNotificationChannel) SendEmailNotificationAccordingToPredicates(
	ctx context.Context,
	payload model.CommonNotificationPayload) (err error) {

	for _, stub := range p.EmailNotificationStub {
		if stub.IsSatisfied(ctx, payload) {
			return stub.StubError
		}
	}

	return nil
}

func WithContainsBody(body string) Predicate[model.CommonNotificationPayload] {
	return func(ctx context.Context, payload model.CommonNotificationPayload) bool {
		return strings.Contains(payload.Body, body)
	}
}
