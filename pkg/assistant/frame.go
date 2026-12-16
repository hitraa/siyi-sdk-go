// Package assistant implements the SIYI Link / Extended Configuration (0xAA) protocol.
package assistant

import (
	"encoding/binary"
	"fmt"

	"github.com/hitraa/siyi-sdk-go/pkg/protocol"
)

// Framing constants for the SIYI Extended Configuration (0xAA) protocol.
const (
	// STX is the start-of-frame marker.
	STX uint8 = 0xAA
	// ETX is the end-of-frame marker.
	ETX uint8 = 0x66

	// DefaultVersion is the standard protocol version byte.
	DefaultVersion uint8 = 0x01
	// DefaultType is the standard command packet type byte.
	DefaultType uint8 = 0x02
	// FlagUseCRC enables the trailing 2-byte CRC-16/XMODEM checksum.
	FlagUseCRC uint8 = 0x08

	// SrcAssistant identifies the host controller as the frame source.
	SrcAssistant uint8 = 0xD0

	// HeaderLen is the fixed 11-byte header length preceding the payload.
	HeaderLen = 11
	// MinFrameLen is the minimum frame length with an empty payload (HeaderLen + ETX).
	MinFrameLen = 12
)

// Target device IDs for extended configuration frames.
const (
	TargetRC     uint8 = 0x10
	TargetCamera uint8 = 0x2C
	TargetGimbal uint8 = 0x2E
)

// Module IDs for extended configuration frames.
const (
	ModuleRC     uint8 = 0x10
	ModuleConfig uint8 = 0x11
	ModuleSystem uint8 = 0xF0
)

// Frame represents a SIYI Extended Configuration (0xAA) protocol frame.
type Frame struct {
	Flags  uint8
	Type   uint8
	Seq    uint16
	Src    uint8
	Target uint8
	Module uint8
	Cmd    uint8
	Data   []byte
}

// Encode serializes the Frame into wire bytes.
// When Flags has FlagUseCRC (0x08), a 2-byte CRC-16/XMODEM checksum is appended.
func (f Frame) Encode() []byte {
	flags := f.Flags
	if flags == 0 {
		flags = DefaultVersion
	}
	typ := f.Type
	if typ == 0 {
		typ = DefaultType
	}
	seq := f.Seq
	if seq == 0 {
		seq = 1
	}
	src := f.Src
	if src == 0 {
		src = SrcAssistant
	}

	dataLen := len(f.Data)
	totalLen := MinFrameLen + dataLen
	useCRC := (flags & FlagUseCRC) != 0
	if useCRC {
		totalLen += 2
	}

	buf := make([]byte, totalLen)
	buf[0] = STX
	buf[1] = flags
	buf[2] = typ
	buf[3] = uint8(dataLen)
	buf[4] = 0x55
	binary.LittleEndian.PutUint16(buf[5:7], seq)
	buf[7] = src
	buf[8] = f.Target
	buf[9] = f.Module
	buf[10] = f.Cmd
	if dataLen > 0 {
		copy(buf[11:11+dataLen], f.Data)
	}
	buf[11+dataLen] = ETX

	if useCRC {
		crc := protocol.CRC16(buf[:11+dataLen])
		binary.LittleEndian.PutUint16(buf[12+dataLen:14+dataLen], crc)
	}
	return buf
}

// ParseFrame decodes and validates a SIYI Assistant (0xAA) wire frame.
func ParseFrame(raw []byte) (*Frame, error) {
	if len(raw) < MinFrameLen {
		return nil, fmt.Errorf("frame too short: %d bytes", len(raw))
	}
	if raw[0] != STX {
		return nil, fmt.Errorf("invalid STX: 0x%02X", raw[0])
	}
	if raw[4] != 0x55 {
		return nil, fmt.Errorf("invalid sub-STX: 0x%02X", raw[4])
	}

	dataLen := int(raw[3])
	flags := raw[1]
	useCRC := (flags & FlagUseCRC) != 0
	expectedLen := MinFrameLen + dataLen
	if useCRC {
		expectedLen += 2
	}
	if len(raw) < expectedLen {
		return nil, fmt.Errorf("truncated frame: got %d, expected %d", len(raw), expectedLen)
	}
	if raw[11+dataLen] != ETX {
		return nil, fmt.Errorf("invalid ETX: 0x%02X", raw[11+dataLen])
	}

	if useCRC {
		want := binary.LittleEndian.Uint16(raw[12+dataLen : 14+dataLen])
		got := protocol.CRC16(raw[:11+dataLen])
		if want != got {
			return nil, fmt.Errorf("CRC mismatch: got 0x%04X, want 0x%04X", got, want)
		}
	}

	data := make([]byte, dataLen)
	copy(data, raw[11:11+dataLen])

	return &Frame{
		Flags:  flags,
		Type:   raw[2],
		Seq:    binary.LittleEndian.Uint16(raw[5:7]),
		Src:    raw[7],
		Target: raw[8],
		Module: raw[9],
		Cmd:    raw[10],
		Data:   data,
	}, nil
}
