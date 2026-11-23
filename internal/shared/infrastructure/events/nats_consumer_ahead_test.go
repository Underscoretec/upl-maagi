package events

import "testing"

func TestConsumerAheadOfStream(t *testing.T) {
	cases := []struct {
		delivered, last uint64
		want            bool
	}{
		{0, 0, false},           // new consumer, empty stream
		{330778, 330778, false}, // caught up
		{100, 330778, false},    // behind: messages to process
		{882087, 330778, true},  // the stream's sequence went back under it
	}
	for _, c := range cases {
		if got := consumerAheadOfStream(c.delivered, c.last); got != c.want {
			t.Errorf("consumerAheadOfStream(%d, %d) = %v, want %v", c.delivered, c.last, got, c.want)
		}
	}
}
