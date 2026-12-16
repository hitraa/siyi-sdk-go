package assistant

import (
	"bytes"
	"testing"
)

func TestFrameEncodeParse_NoCRC(t *testing.T) {
	orig := BuildSetSportMode(true)
	raw := orig.Encode()

	if len(raw) != MinFrameLen+1 {
		t.Fatalf("expected length %d, got %d", MinFrameLen+1, len(raw))
	}
	if raw[0] != STX || raw[len(raw)-1] != ETX {
		t.Fatalf("invalid STX/ETX in %x", raw)
	}

	parsed, err := ParseFrame(raw)
	if err != nil {
		t.Fatalf("ParseFrame failed: %v", err)
	}
	if parsed.Target != TargetGimbal || parsed.Module != ModuleConfig || parsed.Cmd != CmdSetSportMode {
		t.Errorf("unexpected header fields: %+v", parsed)
	}
	if !bytes.Equal(parsed.Data, []byte{1}) {
		t.Errorf("unexpected payload: %x", parsed.Data)
	}
}

func TestFrameEncodeParse_WithCRC(t *testing.T) {
	orig := BuildSetFollowSpeed(42)
	orig.Flags = DefaultVersion | FlagUseCRC
	raw := orig.Encode()

	if len(raw) != MinFrameLen+1+2 {
		t.Fatalf("expected length %d, got %d", MinFrameLen+3, len(raw))
	}

	parsed, err := ParseFrame(raw)
	if err != nil {
		t.Fatalf("ParseFrame failed: %v", err)
	}
	if !bytes.Equal(parsed.Data, []byte{42}) {
		t.Errorf("unexpected payload: %x", parsed.Data)
	}

	// Corrupt CRC and verify rejection
	raw[len(raw)-1] ^= 0xFF
	if _, err := ParseFrame(raw); err == nil {
		t.Errorf("expected CRC mismatch error, got nil")
	}
}

func TestExtendedBuilders(t *testing.T) {
	cases := []struct {
		name   string
		frame  Frame
		target uint8
		cmd    uint8
		data   []byte
	}{
		{"VBR", BuildSetCameraVBR(true), TargetCamera, CmdSetCameraVBR, []byte{1}},
		{"SubStreamSyncRec", BuildSetSubStreamSyncRec(false), TargetCamera, CmdSetSubStreamSyncRec, []byte{0}},
		{"AutoRecord", BuildSetAutoRecordOnBoot(true), TargetGimbal, CmdSetHDMICVBS, []byte{1}},
		{"CameraLabel", BuildSetCameraLabel(true), TargetGimbal, CmdSetCameraLabel, []byte{1}},
		{"IRZoomLinkage", BuildSetIRZoomLinkage(true), TargetGimbal, CmdSetIRZoomLinkage, []byte{1}},
		{"CTLChannels", BuildGetGimbalCTLChannels(), TargetGimbal, CmdGetGimbalCTLCh, nil},
		{"ACCCali", BuildACCCalibration(1), TargetGimbal, CmdACCCalibrate, []byte{1}},
		{"IMUGyroCali", BuildIMUGyroCalibration(1), TargetGimbal, CmdIMUGyroCalibrate, []byte{1}},
		{"CalibStatus", BuildGetCalibrationStatus(), TargetGimbal, CmdGetCalibStatus, nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw := tc.frame.Encode()
			parsed, err := ParseFrame(raw)
			if err != nil {
				t.Fatalf("ParseFrame failed: %v", err)
			}
			if parsed.Target != tc.target || parsed.Cmd != tc.cmd {
				t.Errorf("got target=0x%02X cmd=0x%02X, want target=0x%02X cmd=0x%02X", parsed.Target, parsed.Cmd, tc.target, tc.cmd)
			}
			if !bytes.Equal(parsed.Data, tc.data) {
				t.Errorf("got data=%x, want %x", parsed.Data, tc.data)
			}
		})
	}
}
