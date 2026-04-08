package pubsub

import (
	"testing"
	"time"

	"github.com/muhammadnabeelmehmood/redis-clone-golang/internal/protocol"
)

func TestBrokerSubscribe(t *testing.T) {
	broker := NewBroker()
	sub := NewSubscriber("client-1")

	count := broker.Subscribe("ch1", sub)
	if count != 1 {
		t.Errorf("expected subscription count 1, got %d", count)
	}

	count = broker.Subscribe("ch2", sub)
	if count != 2 {
		t.Errorf("expected subscription count 2, got %d", count)
	}
}

func TestBrokerUnsubscribe(t *testing.T) {
	broker := NewBroker()
	sub := NewSubscriber("client-1")

	broker.Subscribe("ch1", sub)
	broker.Subscribe("ch2", sub)

	remaining := broker.Unsubscribe("ch1", "client-1")
	if remaining != 1 {
		t.Errorf("expected 1 remaining subscription, got %d", remaining)
	}
}

func TestBrokerUnsubscribeNonExistent(t *testing.T) {
	broker := NewBroker()
	remaining := broker.Unsubscribe("ch1", "nonexistent")
	if remaining != 0 {
		t.Errorf("expected 0 remaining, got %d", remaining)
	}
}

func TestBrokerUnsubscribeAll(t *testing.T) {
	broker := NewBroker()
	sub := NewSubscriber("client-1")

	broker.Subscribe("ch1", sub)
	broker.Subscribe("ch2", sub)
	broker.Subscribe("ch3", sub)

	broker.UnsubscribeAll("client-1")

	channels := broker.SubscribedChannels("client-1")
	if len(channels) != 0 {
		t.Errorf("expected 0 channels after UnsubscribeAll, got %d", len(channels))
	}
}

func TestBrokerPublish(t *testing.T) {
	broker := NewBroker()
	sub1 := NewSubscriber("client-1")
	sub2 := NewSubscriber("client-2")

	broker.Subscribe("news", sub1)
	broker.Subscribe("news", sub2)

	count := broker.Publish("news", "breaking news")
	if count != 2 {
		t.Errorf("expected 2 receivers, got %d", count)
	}

	select {
	case msg := <-sub1.Messages:
		if msg.Type != protocol.Array || len(msg.Array) != 3 {
			t.Error("expected 3-element array message")
		}
		if msg.Array[0].Str != "message" {
			t.Errorf("expected 'message', got '%s'", msg.Array[0].Str)
		}
		if msg.Array[1].Str != "news" {
			t.Errorf("expected channel 'news', got '%s'", msg.Array[1].Str)
		}
		if msg.Array[2].Str != "breaking news" {
			t.Errorf("expected payload 'breaking news', got '%s'", msg.Array[2].Str)
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("timeout waiting for message on sub1")
	}

	select {
	case msg := <-sub2.Messages:
		if msg.Array[2].Str != "breaking news" {
			t.Error("sub2 should receive same message")
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("timeout waiting for message on sub2")
	}
}

func TestBrokerPublishNoSubscribers(t *testing.T) {
	broker := NewBroker()
	count := broker.Publish("empty-channel", "hello")
	if count != 0 {
		t.Errorf("expected 0 receivers, got %d", count)
	}
}

func TestBrokerPublishDifferentChannels(t *testing.T) {
	broker := NewBroker()
	sub := NewSubscriber("client-1")

	broker.Subscribe("ch1", sub)

	broker.Publish("ch2", "should not receive")

	select {
	case <-sub.Messages:
		t.Error("subscriber should not receive message from different channel")
	case <-time.After(50 * time.Millisecond):
	}
}

func TestBrokerSubscribedChannels(t *testing.T) {
	broker := NewBroker()
	sub := NewSubscriber("client-1")

	broker.Subscribe("ch1", sub)
	broker.Subscribe("ch2", sub)

	channels := broker.SubscribedChannels("client-1")
	if len(channels) != 2 {
		t.Errorf("expected 2 channels, got %d", len(channels))
	}
}

func TestBrokerSubscribedChannelsEmpty(t *testing.T) {
	broker := NewBroker()
	channels := broker.SubscribedChannels("nonexistent")
	if len(channels) != 0 {
		t.Errorf("expected 0 channels, got %d", len(channels))
	}
}

func TestBrokerChannelCleanup(t *testing.T) {
	broker := NewBroker()
	sub := NewSubscriber("client-1")

	broker.Subscribe("ch1", sub)
	broker.Unsubscribe("ch1", "client-1")

	if _, exists := broker.channels["ch1"]; exists {
		t.Error("empty channel should be cleaned up")
	}
}

func TestBrokerMultipleSubscribers(t *testing.T) {
	broker := NewBroker()

	for i := 0; i < 10; i++ {
		sub := NewSubscriber("client-" + string(rune('0'+i)))
		broker.Subscribe("broadcast", sub)
	}

	count := broker.Publish("broadcast", "hello everyone")
	if count != 10 {
		t.Errorf("expected 10 receivers, got %d", count)
	}
}

func TestNewSubscriber(t *testing.T) {
	sub := NewSubscriber("test-id")
	if sub.ID != "test-id" {
		t.Errorf("expected ID 'test-id', got '%s'", sub.ID)
	}
	if cap(sub.Messages) != 256 {
		t.Errorf("expected buffer capacity 256, got %d", cap(sub.Messages))
	}
}
