package companion

import (
	"bytes"
	"encoding/binary"
	"math"
)

// Read only container headers/frame lengths. Never persist the bytes, trust
// client-reported duration, or fetch a remote asset for metering.
type mediaInfo struct {
	seconds, fps              float64
	width, height             int
	audio, video, tracksKnown bool
}

// 从容器头与时间信息读取时长、尺寸等计费依据，不需要完整解码或播放用户媒体。
func probeMedia(b []byte) mediaInfo {
	var m mediaInfo
	if len(b) < 8 {
		return m
	}
	switch {
	case string(b[:4]) == "RIFF":
		var size int64
		rate, ch, bits, err := readPCMInfo(b, &size)
		if err == nil && size > 0 {
			m.seconds = float64(size*8) / float64(rate*ch*bits)
		}
	case string(b[:4]) == "OggS":
		m.seconds = oggSeconds(b)
	case string(b[:4]) == "fLaC" && len(b) >= 42 && b[4]&127 == 0 && binary.BigEndian.Uint32(b[4:])&0xffffff == 34:
		packed := binary.BigEndian.Uint64(b[18:])
		if rate := packed >> 44; rate > 0 {
			m.seconds = float64(packed&((1<<36)-1)) / float64(rate)
		}
	case string(b[4:8]) == "ftyp":
		m = mp4Info(b)
	case binary.BigEndian.Uint32(b) == 0x1a45dfa3:
		m = webmInfo(b)
	case string(b[:3]) == "ID3" || b[0] == 0xff:
		m.seconds = mp3Seconds(b)
	}
	if !(m.seconds > 0 && m.seconds <= 86400) {
		m.seconds = 0
	}
	if !(m.fps > 0 && m.fps <= 1000) {
		m.fps = 0
	}
	return m
}

func oggSeconds(b []byte) float64 {
	var id, rate uint32
	var skip uint64
	for page := 0; len(b) >= 27; page++ {
		if string(b[:4]) != "OggS" || b[4] != 0 {
			return 0
		}
		head := 27 + int(b[26])
		if head > len(b) {
			return 0
		}
		n := head
		for _, v := range b[27:head] {
			n += int(v)
		}
		if n > len(b) {
			return 0
		}
		if page == 0 {
			id = binary.LittleEndian.Uint32(b[14:])
			data := b[head:n]
			switch {
			case len(data) >= 19 && string(data[:8]) == "OpusHead":
				rate = 48000
				skip = uint64(binary.LittleEndian.Uint16(data[10:]))
			case len(data) >= 30 && string(data[:7]) == "\x01vorbis":
				rate = binary.LittleEndian.Uint32(data[12:])
			default:
				return 0
			}
		}
		if binary.LittleEndian.Uint32(b[14:]) != id {
			return 0
		}
		if b[5]&4 != 0 && n == len(b) && rate > 0 {
			end := binary.LittleEndian.Uint64(b[6:])
			if end > skip {
				return float64(end-skip) / float64(rate)
			}
		}
		b = b[n:]
	}
	return 0
}

// Count MPEG Layer III frame samples, including variable bit rate streams.
// Do not extrapolate from file size or the bitrate of the first frame.
// 解析音频帧来估算有效时长，变码率文件不能简单按文件大小除以固定码率。
func mp3Seconds(b []byte) float64 {
	if len(b) >= 10 && string(b[:3]) == "ID3" {
		n := 0
		for _, v := range b[6:10] {
			if v >= 128 {
				return 0
			}
			n = n*128 + int(v)
		}
		n += 10
		if b[3] == 4 && b[5]&16 != 0 {
			n += 10
		}
		if n > len(b) {
			return 0
		}
		b = b[n:]
	}
	if len(b) >= 128 && string(b[len(b)-128:len(b)-125]) == "TAG" {
		b = b[:len(b)-128]
	}
	var samples, rate int
	for len(b) > 0 {
		if len(b) < 4 || b[0] != 255 || b[1]&0xe6 != 0xe2 {
			return 0
		}
		ver, bi, ri := b[1]>>3&3, b[2]>>4, b[2]>>2&3
		if ver == 1 || bi == 0 || bi == 15 || ri == 3 {
			return 0
		}
		hz := [...]int{44100, 48000, 32000}[ri]
		kbps := [...]int{0, 32, 40, 48, 56, 64, 80, 96, 112, 128, 160, 192, 224, 256, 320}[bi]
		count := 1152
		if ver != 3 {
			count = 576
			hz /= 2
			if ver == 0 {
				hz /= 2
			}
			kbps = [...]int{0, 8, 16, 24, 32, 40, 48, 56, 64, 80, 96, 112, 128, 144, 160}[bi]
		}
		if rate != 0 && rate != hz {
			return 0
		}
		rate = hz
		n := count*125*kbps/hz + int((b[2]>>1)&1)
		if n > len(b) {
			return 0
		}
		// A Xing/Info frame holds seek metadata and no audio.
		if samples != 0 || !(bytes.Contains(b[:min(n, 48)], []byte("Xing")) || bytes.Contains(b[:min(n, 48)], []byte("Info"))) {
			samples += count
		}
		b = b[n:]
	}
	if rate == 0 {
		return 0
	}
	return float64(samples) / float64(rate)
}

// Visit direct children only, with fixed maximum nesting via the caller.
// 按容器声明的区块长度定位下一个区块，解析前必须保证未越过当前数据范围。
func mp4Boxes(b []byte, visit func(string, []byte)) bool {
	for len(b) > 0 {
		if len(b) < 8 {
			return false
		}
		n, head := uint64(binary.BigEndian.Uint32(b)), 8
		if n == 1 {
			if len(b) < 16 {
				return false
			}
			n, head = binary.BigEndian.Uint64(b[8:]), 16
		} else if n == 0 {
			n = uint64(len(b))
		}
		if n < uint64(head) || n > uint64(len(b)) {
			return false
		}
		visit(string(b[4:8]), b[head:n])
		b = b[n:]
	}
	return true
}
func mp4Child(b []byte, name string) []byte {
	var child []byte
	mp4Boxes(b, func(k string, data []byte) {
		if k == name {
			child = data
		}
	})
	return child
}
func mp4Duration(h []byte) float64 {
	if len(h) < 20 {
		return 0
	}
	var scale uint32
	var duration uint64
	if h[0] == 1 && len(h) >= 32 {
		scale = binary.BigEndian.Uint32(h[20:])
		duration = binary.BigEndian.Uint64(h[24:])
	} else if h[0] == 0 {
		scale = binary.BigEndian.Uint32(h[12:])
		duration = uint64(binary.BigEndian.Uint32(h[16:]))
		if duration == math.MaxUint32 {
			return 0
		}
	}
	if scale == 0 {
		return 0
	}
	return float64(duration) / float64(scale)
}
func mp4Info(b []byte) mediaInfo {
	var m mediaInfo
	moov := mp4Child(b, "moov")
	m.seconds = mp4Duration(mp4Child(moov, "mvhd"))
	valid := true
	ok := mp4Boxes(moov, func(k string, track []byte) {
		if k != "trak" {
			return
		}
		media := mp4Child(track, "mdia")
		h := mp4Child(media, "hdlr")
		if len(h) < 12 {
			valid = false
			return
		}
		seconds := mp4Duration(mp4Child(media, "mdhd"))
		if m.seconds == 0 {
			m.seconds = seconds
		}
		switch string(h[8:12]) {
		case "soun":
			m.audio = true
		case "vide":
			m.video = true
			tk := mp4Child(track, "tkhd")
			if len(tk) >= 84 {
				m.width = int(binary.BigEndian.Uint16(tk[len(tk)-8:]))
				m.height = int(binary.BigEndian.Uint16(tk[len(tk)-4:]))
			}
			stsz := mp4Child(mp4Child(mp4Child(media, "minf"), "stbl"), "stsz")
			if len(stsz) >= 12 && seconds > 0 {
				m.fps = float64(binary.BigEndian.Uint32(stsz[8:])) / seconds
			}
		}
	})
	m.tracksKnown = ok && valid && (m.video || m.audio)
	return m
}

// EBML element lengths are variable width. Missing duration (e.g. an
// unfinished recording) remains unknown. Skip clusters without decoding.
func webmEntries(b []byte, visit func(uint64, []byte)) bool {
	for len(b) > 0 {
		var id uint64
		for field := 0; field < 2; field++ {
			if len(b) == 0 || b[0] == 0 {
				return false
			}
			width, bit := 1, byte(128)
			for b[0]&bit == 0 {
				width++
				bit >>= 1
			}
			if width > len(b) || field == 0 && width > 4 {
				return false
			}
			v := uint64(b[0])
			if field == 1 {
				v &^= uint64(bit)
			}
			for _, part := range b[1:width] {
				v = v<<8 | uint64(part)
			}
			b = b[width:]
			if field == 0 {
				id = v
				continue
			}
			if v == (uint64(1)<<(width*7))-1 {
				v = uint64(len(b))
			}
			if v > uint64(len(b)) {
				return false
			}
			visit(id, b[:v])
			b = b[v:]
		}
	}
	return true
}

// 根据 WebM 的时间基准和时长字段换算播放秒数，缺失元数据时保留无法测量的结果。
func webmInfo(b []byte) mediaInfo {
	var m mediaInfo
	scale, duration := float64(1000000), 0.0
	number := func(b []byte) uint64 {
		if len(b) > 8 {
			return 0
		}
		var n uint64
		for _, v := range b {
			n = n<<8 | uint64(v)
		}
		return n
	}
	webmEntries(b, func(id uint64, seg []byte) {
		if id != 0x18538067 {
			return
		}
		webmEntries(seg, func(id uint64, part []byte) {
			switch id {
			case 0x1549a966:
				webmEntries(part, func(k uint64, b []byte) {
					if k == 0x2ad7b1 {
						scale = float64(number(b))
					}
					if k == 0x4489 {
						if len(b) == 8 {
							duration = math.Float64frombits(number(b))
						}
						if len(b) == 4 {
							duration = float64(math.Float32frombits(uint32(number(b))))
						}
					}
				})
			case 0x1654ae6b:
				valid := true
				ok := webmEntries(part, func(k uint64, t []byte) {
					if k != 0xae {
						return
					}
					var kind, interval uint64
					if !webmEntries(t, func(key uint64, b []byte) {
						switch key {
						case 0x83:
							kind = number(b)
						case 0x23e383:
							interval = number(b)
						case 0xe0:
							webmEntries(b, func(k uint64, d []byte) {
								if n := number(d); n > 0 && n <= 65535 {
									if k == 0xb0 {
										m.width = int(n)
									} else if k == 0xba {
										m.height = int(n)
									}
								}
							})
						}
					}) || kind == 0 {
						valid = false
					}
					if kind == 1 {
						m.video = true
						if interval > 0 {
							m.fps = 1e9 / float64(interval)
						}
					} else if kind == 2 {
						m.audio = true
					}
				})
				m.tracksKnown = ok && valid && (m.video || m.audio)
			}
		})
	})
	m.seconds = duration * scale / 1e9
	return m
}
