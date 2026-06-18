package service

import (
	"context"

	"github.com/ably/ably-go/ably"

	"ping_chat/pkg/common/xably"
	"ping_chat/pkg/conf"
)

type DriverResult struct {
	DriverMsgID string
}

type MessageDriver interface {
	// MessageDriver 是唯一感知投递后端的位置，service 层不直接依赖 Ably 或未来的推送实现。
	Name() string
	Publish(ctx context.Context, msg *Message) (*DriverResult, error)
	PublishBatch(ctx context.Context, channel string, messages []*Message) (*DriverResult, error)
	Close()
}

type ablyDriver struct {
	client *xably.Client
}

func NewAblyDriver(cfg *conf.Ably) (MessageDriver, error) {
	// Ably 只是第一版 driver 实现，不属于 message 模型本身。
	client, err := xably.NewRESTClient(cfg)
	if err != nil {
		return nil, err
	}
	return &ablyDriver{client: client}, nil
}

func (d *ablyDriver) Name() string {
	return DefaultDriverName
}

func (d *ablyDriver) Publish(ctx context.Context, msg *Message) (*DriverResult, error) {
	err := d.client.PublishWithContext(ctx, msg.Channel, msg.EventName, msg.Payload)
	if err != nil {
		return nil, err
	}
	return &DriverResult{}, nil
}

func (d *ablyDriver) PublishBatch(ctx context.Context, channel string, messages []*Message) (*DriverResult, error) {
	if len(messages) == 1 {
		return d.Publish(ctx, messages[0])
	}

	// Ably 的批量接口要求同一批消息属于同一 channel；dispatcher 按 channel 分桶来保证这一点。
	batch := make([]*ably.Message, 0, len(messages))
	for _, msg := range messages {
		batch = append(batch, xably.Message(msg.EventName, msg.Payload))
	}
	err := d.client.PublishMultipleWithContext(ctx, channel, batch)
	if err != nil {
		return nil, err
	}
	return &DriverResult{}, nil
}

func (d *ablyDriver) Close() {
	if d.client != nil {
		d.client.Close()
	}
}
