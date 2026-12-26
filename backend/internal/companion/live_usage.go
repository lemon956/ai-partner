package companion

import (
	"context"
	"sync"
)

type meteredLive struct {
	LiveSession
	meter       *usageMeter
	mu          sync.Mutex
	once        sync.Once
	bytes       int
	outputBytes int
	characters  int
	failure     error
	protocol    string
}
type boundedLive struct {
	LiveSession
	cancel context.CancelFunc
	once   sync.Once
}

func (s *boundedLive) Close() error {
	var err error
	s.once.Do(func() { s.cancel(); err = s.LiveSession.Close() })
	return err
}

// 在实时会话外包装收发方法，分别统计上行输入和下行输出，结束时统一记录。
func meterLive(ctx context.Context, p *CompatibleProvider, v Profile, s LiveSession) LiveSession {
	return &meteredLive{LiveSession: s, meter: p.meter(ctx, v), protocol: v.driverID()}
}
func (s *meteredLive) Send(ctx context.Context, in LiveInput) error {
	e := s.LiveSession.Send(ctx, in)
	s.mu.Lock()
	defer s.mu.Unlock()
	if e != nil {
		s.failure = e
	} else {
		s.bytes += len(in.Audio)
		s.characters += len([]rune(in.Text))
		for _, m := range in.History {
			s.characters += len([]rune(m.Text))
		}
	}
	return e
}
func (s *meteredLive) Read(ctx context.Context) (LiveEvent, error) {
	for {
		event, e := s.LiveSession.Read(ctx)
		s.mu.Lock()
		if e != nil {
			s.failure = e
		}
		if event.Type == "usage" {
			if s.protocol == "gemini.live" {
				observeGenerationUsage(s.meter, "gemini.generate_content", event.Usage)
			} else {
				s.meter.observe(event.Usage)
			}
		}
		s.outputBytes += len(event.Audio)
		s.mu.Unlock()
		if e != nil || event.Type != "usage" {
			return event, e
		}
	}
}
func (s *meteredLive) Close() error {
	e := s.LiveSession.Close()
	s.once.Do(func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.meter.err = s.failure
		s.meter.record.Units["audio_seconds"] = float64(s.bytes) / 32000
		s.meter.record.Units["audio_input_bytes"] = float64(s.bytes)
		s.meter.record.Units["audio_output_bytes"] = float64(s.outputBytes)
		s.meter.record.Units["audio_output_seconds"] = float64(s.outputBytes) / 48000
		s.meter.record.Units["characters"] = float64(s.characters)
		s.meter.finish()
	})
	return e
}
