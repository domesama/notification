package notichannel

import "fmt"

// ChannelError wraps an error with the channel type that produced it
type ChannelError struct {
	Channel ChannelType `json:"channel"`
	Err     error       `json:"-"`
}

func NewChannelError(channel ChannelType, err error) ChannelError {
	return ChannelError{
		Channel: channel,
		Err:     err,
	}
}

func (e ChannelError) Error() string {
	return fmt.Sprintf("channel %s failed: %v", e.Channel, e.Err)
}

func (e ChannelError) Unwrap() error {
	return e.Err
}
