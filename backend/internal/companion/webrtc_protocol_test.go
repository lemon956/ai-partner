package companion

import (
	"context"
	"encoding/json"
	"github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestWebRTCRealSDPDataChannelAndSRTPAudio(t *testing.T) {
	audioReceived := make(chan struct{}, 1)
	var peer *webrtc.PeerConnection
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if e := r.ParseMultipartForm(2 << 20); e != nil {
			t.Error(e)
			return
		}
		if r.Header.Get("X-Model-Key") != "rtc-key" {
			t.Error("auth missing")
		}
		var session map[string]any
		_ = json.Unmarshal([]byte(r.FormValue("session")), &session)
		if session["type"] != "transcription" {
			t.Error("not independent transcription", session)
		}
		api, _ := rtcAPI()
		var e error
		peer, e = api.NewPeerConnection(webrtc.Configuration{})
		if e != nil {
			t.Error(e)
			return
		}
		track, _ := webrtc.NewTrackLocalStaticSample(webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypePCMU, ClockRate: 8000, Channels: 1}, "remote", "fixture")
		_, _ = peer.AddTrack(track)
		peer.OnDataChannel(func(dc *webrtc.DataChannel) {
			dc.OnOpen(func() { _ = dc.SendText(`{"type":"session.created"}`) })
			dc.OnMessage(func(m webrtc.DataChannelMessage) {
				if !strings.Contains(string(m.Data), "conversation.item.create") {
					return
				}
				_ = dc.SendText(`{"type":"response.output_text.delta","delta":"hello"}`)
				_ = dc.SendText(`{"type":"response.done","response":{"status":"completed"}}`)
			})
		})
		peer.OnTrack(func(remote *webrtc.TrackRemote, _ *webrtc.RTPReceiver) {
			packet, _, e := remote.ReadRTP()
			if e != nil {
				return
			}
			if len(packet.Payload) != 160 {
				t.Error("bad RTP packet", len(packet.Payload))
			}
			_ = track.WriteSample(media.Sample{Data: packet.Payload, Duration: 20 * time.Millisecond})
			select {
			case audioReceived <- struct{}{}:
			default:
			}
		})
		if e = peer.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeOffer, SDP: r.FormValue("sdp")}); e != nil {
			t.Error(e)
			return
		}
		answer, e := peer.CreateAnswer(nil)
		if e != nil {
			t.Error(e)
			return
		}
		gathered := webrtc.GatheringCompletePromise(peer)
		_ = peer.SetLocalDescription(answer)
		select {
		case <-gathered:
		case <-r.Context().Done():
			return
		}
		w.Header().Set("Content-Type", "application/sdp")
		_, _ = io.WriteString(w, peer.LocalDescription().SDP)
	}))
	defer upstream.Close()
	defer func() {
		if peer != nil {
			peer.Close()
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	p := NewCompatibleProvider()
	p.ResolveSecret = func(string) string { return "rtc-key" }
	v := operationFixture("openai.realtime.webrtc", "stt_stream", "duplex_stream", upstream.URL)
	v, _, _ = p.operation(v, "stt_stream")
	session, e := openRealtimeWebRTC(ctx, p, v, LiveOptions{})
	if e != nil {
		t.Fatal(e)
	}
	defer session.Close()
	if e = session.Send(ctx, LiveInput{Audio: make([]byte, 640)}); e != nil {
		t.Fatal(e)
	}
	select {
	case <-audioReceived:
	case <-ctx.Done():
		t.Fatal("encrypted RTP never arrived")
	}
	event, e := session.Read(ctx)
	if e != nil || event.Type != "audio" || len(event.Audio) < 900 {
		t.Fatal(event.Type, len(event.Audio), e)
	}
	if e = session.Send(ctx, LiveInput{Text: "hello"}); e != nil {
		t.Fatal(e)
	}
	event, e = session.Read(ctx)
	if e != nil || event.Type != "text" || event.Text != "hello" {
		t.Fatal(event, e)
	}
	event, e = session.Read(ctx)
	if e != nil || event.Type != "turn_complete" {
		t.Fatal(event, e)
	}
}
func TestWebRTCCodecAndInvalidToolEvents(t *testing.T) {
	for _, x := range []int16{-30000, -1024, 0, 1024, 30000} {
		decoded := muLawDecode(muLawEncode(x))
		difference := int(decoded) - int(x)
		if difference < 0 {
			difference = -difference
		}
		if difference > 1024 {
			t.Fatal("G711 codec", x, decoded)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s := &rtcLive{ctx: ctx, cancel: cancel, queue: make(chan LiveEvent, 16), fault: make(chan error, 1), calls: map[string]NativeToolCall{}, items: map[string]NativeToolCall{}, allowed: map[string]bool{"lookup": true}, partials: map[string]string{}}
	if e := s.consume([]byte(`{"type":"response.output_item.added","item":{"type":"function_call","id":"i","call_id":"c","name":"delete_all"}}`)); e != nil {
		t.Fatal(e)
	}
	if e := s.consume([]byte(`{"type":"response.function_call_arguments.done","item_id":"i","arguments":"{}"}`)); e == nil {
		t.Fatal("undeclared function accepted")
	}
}
