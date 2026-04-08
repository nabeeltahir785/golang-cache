package pubsub

import (
	"sync"

	"github.com/muhammadnabeelmehmood/redis-clone-golang/internal/protocol"
)

type Subscriber struct {
	ID       string
	Messages chan *protocol.RESPValue
}

func NewSubscriber(id string) *Subscriber {
	return &Subscriber{
		ID:       id,
		Messages: make(chan *protocol.RESPValue, 256),
	}
}

type Broker struct {
	mu       sync.RWMutex
	channels map[string]map[string]*Subscriber
}

func NewBroker() *Broker {
	return &Broker{
		channels: make(map[string]map[string]*Subscriber),
	}
}

func (b *Broker) Subscribe(channel string, subscriber *Subscriber) int {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.channels[channel] == nil {
		b.channels[channel] = make(map[string]*Subscriber)
	}
	b.channels[channel][subscriber.ID] = subscriber

	return b.countSubscriptions(subscriber.ID)
}

func (b *Broker) Unsubscribe(channel string, subscriberID string) int {
	b.mu.Lock()
	defer b.mu.Unlock()

	if subscribers, exists := b.channels[channel]; exists {
		delete(subscribers, subscriberID)

		if len(subscribers) == 0 {
			delete(b.channels, channel)
		}
	}

	return b.countSubscriptions(subscriberID)
}

func (b *Broker) UnsubscribeAll(subscriberID string) {
	b.mu.Lock()
	defer b.mu.Unlock()

	for channel, subscribers := range b.channels {
		delete(subscribers, subscriberID)
		if len(subscribers) == 0 {
			delete(b.channels, channel)
		}
	}
}

func (b *Broker) Publish(channel, message string) int64 {
	b.mu.RLock()
	defer b.mu.RUnlock()

	subscribers, exists := b.channels[channel]
	if !exists {
		return 0
	}

	respMessage := protocol.NewArray([]*protocol.RESPValue{
		protocol.NewBulkString("message"),
		protocol.NewBulkString(channel),
		protocol.NewBulkString(message),
	})

	var receiverCount int64
	for _, subscriber := range subscribers {
		select {
		case subscriber.Messages <- respMessage:
			receiverCount++
		default:
		}
	}

	return receiverCount
}

func (b *Broker) SubscribedChannels(subscriberID string) []string {
	b.mu.RLock()
	defer b.mu.RUnlock()

	subscribedChannels := make([]string, 0)
	for channel, subscribers := range b.channels {
		if _, exists := subscribers[subscriberID]; exists {
			subscribedChannels = append(subscribedChannels, channel)
		}
	}
	return subscribedChannels
}

func (b *Broker) countSubscriptions(subscriberID string) int {
	count := 0
	for _, subscribers := range b.channels {
		if _, exists := subscribers[subscriberID]; exists {
			count++
		}
	}
	return count
}
