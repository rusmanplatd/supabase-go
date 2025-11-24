package benchmarks

import (
	"fmt"
	"testing"
	"time"

	"github.com/rusmanplatd/supabase-go/pkg/realtime"
)

func BenchmarkRealtimeChannelSubscribe(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		channelName := fmt.Sprintf("bench:channel:%d", i)
		channel := benchClient.Channel(channelName, nil)
		channel.Subscribe(nil, 0)
		benchClient.RemoveChannel(channel)
	}
}

func BenchmarkRealtimeBroadcast(b *testing.B) {
	channel := benchClient.Channel("bench:broadcast", nil)
	channel.Subscribe(nil, 0)
	defer benchClient.RemoveChannel(channel)

	time.Sleep(100 * time.Millisecond) // Wait for subscription

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = channel.Send(map[string]interface{}{
			"type":  "broadcast",
			"event": "benchmark",
			"payload": map[string]interface{}{
				"count": i,
			},
		}, nil)
	}
}

func BenchmarkRealtimePresenceTrack(b *testing.B) {
	channel := benchClient.Channel("bench:presence", nil)
	channel.Subscribe(nil, 0)
	defer benchClient.RemoveChannel(channel)

	time.Sleep(100 * time.Millisecond)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = channel.Track(map[string]interface{}{
			"user_id": fmt.Sprintf("user-%d", i),
			"online":  true,
		}, nil)
	}
}

func BenchmarkRealtimePresenceUntrack(b *testing.B) {
	channel := benchClient.Channel("bench:presence", nil)
	channel.Subscribe(nil, 0)
	defer benchClient.RemoveChannel(channel)

	time.Sleep(100 * time.Millisecond)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = channel.Untrack(nil)
	}
}

func BenchmarkRealtimePostgresChanges(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		channelName := fmt.Sprintf("bench:changes:%d", i)
		channel := benchClient.Channel(channelName, nil)

		channel.On(realtime.ListenTypePostgresChanges, map[string]string{
			"event":  "INSERT",
			"schema": "public",
		}, func(payload interface{}) {
			// Handle insert
		})

		channel.Subscribe(nil, 0)
		benchClient.RemoveChannel(channel)
	}
}

func BenchmarkRealtimeMultipleChannels(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Subscribe to 5 channels
		channels := make([]*realtime.Channel, 5)
		for j := 0; j < 5; j++ {
			channelName := fmt.Sprintf("bench:multi:%d:%d", i, j)
			channels[j] = benchClient.Channel(channelName, nil)
			channels[j].Subscribe(nil, 0)
		}

		// Clean up
		for _, ch := range channels {
			benchClient.RemoveChannel(ch)
		}
	}
}

func BenchmarkRealtimeMessageThroughput(b *testing.B) {
	channel := benchClient.Channel("bench:throughput", nil)
	channel.Subscribe(nil, 0)
	defer benchClient.RemoveChannel(channel)

	time.Sleep(100 * time.Millisecond)

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			_, _ = channel.Send(map[string]interface{}{
				"type":  "broadcast",
				"event": "message",
				"payload": map[string]interface{}{
					"id": i,
				},
			}, nil)
			i++
		}
	})
}
