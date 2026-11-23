package handlers

import "testing"

func TestNewChannelStatusHandler(t *testing.T) {
	dev := NewChannelStatusHandler("localhost", "1025", "mock", "")
	want := map[string]ChannelStatus{
		"email":    {Channel: "email", Provider: "smtp", Configured: true, TestMode: true},
		"sms":      {Channel: "sms", Provider: "mock", Configured: true, TestMode: true},
		"whatsapp": {Channel: "whatsapp", Provider: "", Configured: false, TestMode: false},
	}
	for _, ch := range dev.channels {
		if ch != want[ch.Channel] {
			t.Errorf("%s = %+v, want %+v", ch.Channel, ch, want[ch.Channel])
		}
	}
	prod := NewChannelStatusHandler("smtp.mailprovider.com", "587", "", "")
	if prod.channels[0].TestMode || !prod.channels[0].Configured || prod.channels[1].Configured {
		t.Errorf("prod = %+v", prod.channels)
	}
}
