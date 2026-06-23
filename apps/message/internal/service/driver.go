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
	Publish(ctx context.Context, input *AblySyncInput) (*DriverResult, error)
	PublishBatch(ctx context.Context, channel string, messages []*ably.Message) (*DriverResult, error)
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
	return "ably"
}

func (d *ablyDriver) Publish(ctx context.Context, input *AblySyncInput) (*DriverResult, error) {
	err := d.client.PublishWithContext(ctx, input.Channel, input.Name, input.Data)
	if err != nil {
		return nil, err
	}
	return &DriverResult{}, nil
}

func (d *ablyDriver) PublishBatch(ctx context.Context, channel string, messages []*ably.Message) (*DriverResult, error) {
	err := d.client.PublishMultipleWithContext(ctx, channel, messages)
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
