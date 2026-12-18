//go:build windows

package main

import "encoding/binary"

const (
	msgKey        = 1 // [1][flags][scancode]  flags: bit0 down, bit1 extended
	msgMove       = 2 // [2][dx int16 LE][dy int16 LE]
	msgButton     = 3 // [3][button][down]      button: 1 left, 2 right, 3 middle, 4 x1, 5 x2
	msgWheel      = 4 // [4][delta int16 LE][horizontal]
	msgReleaseAll = 5 // [5]
	msgMode       = 6 // [6][macActive]
)

const protocolVersion = "MACSWITCH/1"
const defaultPort = 47321

func eventKey(down bool, scancode byte, extended bool) [8]byte {
	var ev [8]byte
	ev[0] = msgKey
	if down {
		ev[1] |= 1
	}
	if extended {
		ev[1] |= 2
	}
	ev[2] = scancode
	return ev
}

func eventMove(dx, dy int32) [8]byte {
	var ev [8]byte
	ev[0] = msgMove
	binary.LittleEndian.PutUint16(ev[1:3], uint16(clampInt16(dx)))
	binary.LittleEndian.PutUint16(ev[3:5], uint16(clampInt16(dy)))
	return ev
}

func eventButton(button byte, down bool) [8]byte {
	var ev [8]byte
	ev[0] = msgButton
	ev[1] = button
	if down {
		ev[2] = 1
	}
	return ev
}

func eventWheel(delta int16, horizontal bool) [8]byte {
	var ev [8]byte
	ev[0] = msgWheel
	binary.LittleEndian.PutUint16(ev[1:3], uint16(delta))
	if horizontal {
		ev[3] = 1
	}
	return ev
}

func eventReleaseAll() [8]byte {
	var ev [8]byte
	ev[0] = msgReleaseAll
	return ev
}

func eventMode(macActive bool) [8]byte {
	var ev [8]byte
	ev[0] = msgMode
	if macActive {
		ev[1] = 1
	}
	return ev
}

func eventLen(typ byte) int {
	switch typ {
	case msgKey, msgButton:
		return 3
	case msgMove:
		return 5
	case msgWheel:
		return 4
	case msgReleaseAll:
		return 1
	case msgMode:
		return 2
	}
	return 0
}

func appendEvent(buf []byte, ev [8]byte) []byte {
	n := eventLen(ev[0])
	if n == 0 {
		return buf
	}
	return append(buf, ev[:n]...)
}

func clampInt16(v int32) int16 {
	if v > 32767 {
		return 32767
	}
	if v < -32768 {
		return -32768
	}
	return int16(v)
}
