package ice

import (
	"bytes"
	"encoding/binary"
	"errors"
	"net"
	"testing"
)

type rtcFrameSink struct {
	net.Conn
	verify func([]byte) (int, error)
}

func (s *rtcFrameSink) Write(b []byte) (int, error) {
	if s.verify != nil {
		return s.verify(b)
	}
	return len(b), nil
}

func TestRTCFrame(t *testing.T) {
	for _, n := range []int{0, 1, 1200, 1533, 1534, 1535, 16000} {
		payload := bytes.Repeat([]byte{byte(n)}, n)
		sink := &rtcFrameSink{verify: func(b []byte) (int, error) {
			if len(b) != n+2 || int(binary.BigEndian.Uint16(b)) != n || !bytes.Equal(b[2:], payload) {
				t.Fatal(n)
			}
			return len(b), nil
		}}
		if got, err := writeStreamingPacket(sink, payload); got != n || err != nil {
			t.Fatal(got, err)
		}
	}
	sink := &rtcFrameSink{verify: func([]byte) (int, error) { return 0, net.ErrClosed }}
	if n, err := writeStreamingPacket(sink, []byte{1}); n != 0 || !errors.Is(err, net.ErrClosed) {
		t.Fatal(n, err)
	}
}
func BenchmarkRTCFrame1200(b *testing.B) {
	sink := &rtcFrameSink{}
	p := make([]byte, 1200)
	b.ReportAllocs()
	b.SetBytes(1200)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := writeStreamingPacket(sink, p); err != nil {
			b.Fatal(err)
		}
	}
}
