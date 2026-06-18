package service

import (
	"context"
	"sync"
	"time"

	"ping_chat/apps/message/internal/config"
)

type Dispatcher interface {
	Start()
	Stop()
	Enqueue(ctx context.Context, msg *Message) error
}

type dispatcher struct {
	store         MessageStore
	driver        MessageDriver
	flushInterval time.Duration
	maxBatchSize  int
	queue         chan *Message
	done          chan struct{}
	wg            sync.WaitGroup
}

func NewDispatcher(store MessageStore, driver MessageDriver, cfg config.DispatcherConfig) Dispatcher {
	return &dispatcher{
		store:         store,
		driver:        driver,
		flushInterval: time.Duration(cfg.FlushIntervalMS) * time.Millisecond,
		maxBatchSize:  cfg.MaxBatchSize,
		queue:         make(chan *Message, cfg.QueueSize),
		done:          make(chan struct{}),
	}
}

func (d *dispatcher) Start() {
	d.wg.Add(1)
	go d.run()
}

func (d *dispatcher) Stop() {
	close(d.done)
	d.wg.Wait()
	d.driver.Close()
}

func (d *dispatcher) Enqueue(ctx context.Context, msg *Message) error {
	now := time.Now()
	msg.Status = MessageStatusQueued
	msg.QueuedAt = &now
	msg.UpdatedAt = now
	if err := d.store.UpdateStatus(ctx, msg.ID, MessageStatusQueued, ""); err != nil {
		return err
	}

	// Enqueue 是 HTTP 请求转入异步投递的交接点；成功后即可返回 queued，不等待 Ably。
	select {
	case d.queue <- msg:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-d.done:
		return errDispatcherStopped
	}
}

func (d *dispatcher) run() {
	defer d.wg.Done()

	ticker := time.NewTicker(d.flushInterval)
	defer ticker.Stop()

	buckets := map[string][]*Message{}
	for {
		select {
		case msg := <-d.queue:
			// channel 是批处理维度；同一 channel 的消息会在时间窗口或数量阈值触发后统一 flush。
			buckets[msg.Channel] = append(buckets[msg.Channel], msg)
			if len(buckets[msg.Channel]) >= d.maxBatchSize {
				d.flushChannel(context.Background(), msg.Channel, buckets[msg.Channel])
				delete(buckets, msg.Channel)
			}
		case <-ticker.C:
			d.flushAll(buckets)
		case <-d.done:
			d.flushAll(buckets)
			return
		}
	}
}

func (d *dispatcher) flushAll(buckets map[string][]*Message) {
	for channel, messages := range buckets {
		d.flushChannel(context.Background(), channel, messages)
		delete(buckets, channel)
	}
}

func (d *dispatcher) flushChannel(ctx context.Context, channel string, messages []*Message) {
	if len(messages) == 0 {
		return
	}
	// 现在没有 webhook 确认，所以 pushed 只表示投递驱动接受了请求，不代表客户端已收到。
	for _, msg := range messages {
		_ = d.store.UpdateStatus(ctx, msg.ID, MessageStatusPushing, "")
	}

	_, err := d.driver.PublishBatch(ctx, channel, messages)
	if err != nil {
		for _, msg := range messages {
			_ = d.store.UpdateStatus(ctx, msg.ID, MessageStatusFailed, err.Error())
		}
		return
	}
	for _, msg := range messages {
		_ = d.store.UpdateStatus(ctx, msg.ID, MessageStatusPushed, "")
	}
}
