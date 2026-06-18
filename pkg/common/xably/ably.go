package xably

import (
	"context"
	"errors"
	"time"

	"ping_chat/pkg/conf"

	"github.com/ably/ably-go/ably"
)

var (
	ERROR_ABLY_CONFIG_IS_NIL       = errors.New("ably config is nil")
	ERROR_ABLY_AUTH_IS_EMPTY       = errors.New("ably key and token are empty")
	ERROR_ABLY_CHANNEL_IS_EMPTY    = errors.New("ably channel is empty")
	ERROR_ABLY_EVENT_NAME_IS_EMPTY = errors.New("ably event name is empty")
	ERROR_ABLY_MESSAGE_IS_EMPTY    = errors.New("ably message is empty")
	ERROR_ABLY_REST_IS_NIL         = errors.New("ably rest client is nil")
	ERROR_ABLY_REALTIME_IS_NIL     = errors.New("ably realtime client is nil")
)

type Client struct {
	cfg      *conf.Ably
	rest     *ably.REST
	realtime *ably.Realtime
}

func NewClient(cfg *conf.Ably) (client *Client, err error) {
	return NewRESTClient(cfg)
}

func NewRESTClient(cfg *conf.Ably) (client *Client, err error) {
	var (
		rest *ably.REST
	)
	if err = validateConfig(cfg); err != nil {
		return
	}
	if rest, err = ably.NewREST(clientOptions(cfg)...); err != nil {
		return
	}
	client = &Client{cfg: cfg, rest: rest}
	return
}

func NewRealtimeClient(cfg *conf.Ably) (client *Client, err error) {
	var (
		realtime *ably.Realtime
	)
	if err = validateConfig(cfg); err != nil {
		return
	}
	if realtime, err = ably.NewRealtime(clientOptions(cfg)...); err != nil {
		return
	}
	client = &Client{cfg: cfg, realtime: realtime}
	return
}

func NewFullClient(cfg *conf.Ably) (client *Client, err error) {
	var (
		rest     *ably.REST
		realtime *ably.Realtime
		options  = clientOptions(cfg)
	)
	if err = validateConfig(cfg); err != nil {
		return
	}
	if rest, err = ably.NewREST(options...); err != nil {
		return
	}
	if realtime, err = ably.NewRealtime(options...); err != nil {
		return
	}
	client = &Client{cfg: cfg, rest: rest, realtime: realtime}
	return
}

func (c *Client) Publish(channel string, name string, data interface{}) (err error) {
	return c.PublishWithContext(context.Background(), channel, name, data)
}

func (c *Client) PublishWithContext(ctx context.Context, channel string, name string, data interface{}) (err error) {
	if err = validatePublish(channel, name); err != nil {
		return
	}
	if c.rest == nil {
		err = ERROR_ABLY_REST_IS_NIL
		return
	}
	return c.rest.Channels.Get(channel).Publish(ctx, name, data)
}

func (c *Client) PublishMultiple(channel string, messages []*ably.Message) (err error) {
	return c.PublishMultipleWithContext(context.Background(), channel, messages)
}

func (c *Client) PublishMultipleWithContext(ctx context.Context, channel string, messages []*ably.Message) (err error) {
	if channel == "" {
		err = ERROR_ABLY_CHANNEL_IS_EMPTY
		return
	}
	if len(messages) == 0 {
		err = ERROR_ABLY_MESSAGE_IS_EMPTY
		return
	}
	if c.rest == nil {
		err = ERROR_ABLY_REST_IS_NIL
		return
	}
	return c.rest.Channels.Get(channel).PublishMultiple(ctx, messages)
}

func (c *Client) Rest() *ably.REST {
	return c.rest
}

func (c *Client) Realtime() *ably.Realtime {
	return c.realtime
}

func (c *Client) RestChannel(name string) *ably.RESTChannel {
	if c.rest == nil {
		return nil
	}
	return c.rest.Channels.Get(name)
}

func (c *Client) RealtimeChannel(name string) *ably.RealtimeChannel {
	if c.realtime == nil {
		return nil
	}
	return c.realtime.Channels.Get(name)
}

func (c *Client) Close() {
	if c.realtime != nil {
		c.realtime.Close()
	}
}

func Message(name string, data interface{}) *ably.Message {
	return &ably.Message{Name: name, Data: data}
}

func Messages(name string, list []interface{}) (messages []*ably.Message) {
	var (
		data interface{}
	)
	messages = make([]*ably.Message, 0, len(list))
	for _, data = range list {
		messages = append(messages, Message(name, data))
	}
	return
}

func validateConfig(cfg *conf.Ably) (err error) {
	if cfg == nil {
		err = ERROR_ABLY_CONFIG_IS_NIL
		return
	}
	if cfg.Key == "" && cfg.Token == "" {
		err = ERROR_ABLY_AUTH_IS_EMPTY
		return
	}
	return
}

func validatePublish(channel string, name string) (err error) {
	if channel == "" {
		err = ERROR_ABLY_CHANNEL_IS_EMPTY
		return
	}
	if name == "" {
		err = ERROR_ABLY_EVENT_NAME_IS_EMPTY
		return
	}
	return
}

func clientOptions(cfg *conf.Ably) (options []ably.ClientOption) {
	if cfg.Key != "" {
		options = append(options, ably.WithKey(cfg.Key))
	}
	if cfg.Token != "" {
		options = append(options, ably.WithToken(cfg.Token))
	}
	if cfg.ClientID != "" {
		options = append(options, ably.WithClientID(cfg.ClientID))
	}
	if cfg.Environment != "" {
		options = append(options, ably.WithEnvironment(cfg.Environment))
	}
	if cfg.RestHost != "" {
		options = append(options, ably.WithRESTHost(cfg.RestHost))
	}
	if cfg.RealtimeHost != "" {
		options = append(options, ably.WithRealtimeHost(cfg.RealtimeHost))
	}
	if cfg.EchoMessages {
		options = append(options, ably.WithEchoMessages(cfg.EchoMessages))
	}
	if cfg.IdempotentRESTPublishing {
		options = append(options, ably.WithIdempotentRESTPublishing(cfg.IdempotentRESTPublishing))
	}
	if cfg.HTTPRequestTimeout > 0 {
		options = append(options, ably.WithHTTPRequestTimeout(time.Duration(cfg.HTTPRequestTimeout)*time.Millisecond))
	}
	if cfg.HTTPOpenTimeout > 0 {
		options = append(options, ably.WithHTTPOpenTimeout(time.Duration(cfg.HTTPOpenTimeout)*time.Millisecond))
	}
	if cfg.HTTPMaxRetryCount > 0 {
		options = append(options, ably.WithHTTPMaxRetryCount(cfg.HTTPMaxRetryCount))
	}
	return
}
