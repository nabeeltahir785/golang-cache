package command

import (
	"strings"

	"github.com/muhammadnabeelmehmood/redis-clone-golang/internal/protocol"
	"github.com/muhammadnabeelmehmood/redis-clone-golang/internal/pubsub"
)

func (r *Registry) registerPubSubCommands() {
	r.register("SUBSCRIBE", executeSubscribe, 2, -1)
	r.register("UNSUBSCRIBE", executeUnsubscribe, 1, -1)
	r.register("PUBLISH", executePublish, 3, 3)
}

func executeSubscribe(ctx *Context, args []string) *protocol.RESPValue {
	if ctx.Subscriber == nil {
		ctx.Subscriber = pubsub.NewSubscriber(ctx.ClientID)
	}

	for _, channel := range args[1:] {
		subscriptionCount := ctx.PubSub.Subscribe(channel, ctx.Subscriber)

		confirmation := protocol.NewArray([]*protocol.RESPValue{
			protocol.NewBulkString("subscribe"),
			protocol.NewBulkString(channel),
			protocol.NewInteger(int64(subscriptionCount)),
		})

		ctx.Writer.WriteValue(confirmation)
		ctx.Writer.Flush()
	}

	return nil
}

func executeUnsubscribe(ctx *Context, args []string) *protocol.RESPValue {
	if ctx.Subscriber == nil {
		return protocol.NewInteger(0)
	}

	var channelsToUnsubscribe []string

	if len(args) > 1 {
		channelsToUnsubscribe = args[1:]
	} else {
		channelsToUnsubscribe = ctx.PubSub.SubscribedChannels(ctx.Subscriber.ID)
	}

	for _, channel := range channelsToUnsubscribe {
		remainingCount := ctx.PubSub.Unsubscribe(channel, ctx.Subscriber.ID)

		confirmation := protocol.NewArray([]*protocol.RESPValue{
			protocol.NewBulkString("unsubscribe"),
			protocol.NewBulkString(channel),
			protocol.NewInteger(int64(remainingCount)),
		})

		ctx.Writer.WriteValue(confirmation)
		ctx.Writer.Flush()
	}

	return nil
}

func executePublish(ctx *Context, args []string) *protocol.RESPValue {
	channel := args[1]
	message := args[2]
	receiverCount := ctx.PubSub.Publish(channel, message)
	return protocol.NewInteger(receiverCount)
}

func IsPubSubAllowed(commandName string) bool {
	switch strings.ToUpper(commandName) {
	case "SUBSCRIBE", "UNSUBSCRIBE", "PING", "QUIT":
		return true
	default:
		return false
	}
}
