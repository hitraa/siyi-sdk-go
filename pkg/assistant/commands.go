package assistant

// Extended configuration command IDs for ModuleConfig (0x11).
const (
	CmdSetSportMode        uint8 = 0x0B // TargetGimbal, len=1 (0=off, 1=on)
	CmdSetHDMICVBS         uint8 = 0x0D // TargetGimbal, len=1 or 3
	CmdIMUGyroCalibrate    uint8 = 0x11 // TargetGimbal, len=1
	CmdGetCalibStatus      uint8 = 0x14 // TargetGimbal, len=0
	CmdSetZoomMode         uint8 = 0x15 // TargetGimbal, len=1
	CmdACCCalibrate        uint8 = 0x16 // TargetGimbal, len=1
	CmdSetVDISPSelect      uint8 = 0x19 // TargetGimbal, len=1
	CmdSetIRZoomLinkage    uint8 = 0x1B // TargetGimbal, len=1
	CmdGetGimbalCTLCh      uint8 = 0x22 // TargetGimbal, len=0
	CmdSetIRPseudoColor    uint8 = 0x25 // TargetCamera, len=1
	CmdSetSubStreamSyncRec uint8 = 0x27 // TargetCamera, len=1
	CmdSetCameraLabel      uint8 = 0x29 // TargetGimbal, len=1
	CmdSetIRGain           uint8 = 0x2D // TargetCamera, len=1
	CmdSetFollowSpeed      uint8 = 0x37 // TargetGimbal, len=1
	CmdSetCameraVBR        uint8 = 0x4B // TargetCamera, len=1
)

func boolByte(v bool) byte {
	if v {
		return 1
	}
	return 0
}

// BuildSetSportMode builds a frame to enable or disable gimbal Sport Mode.
func BuildSetSportMode(enabled bool) Frame {
	return Frame{
		Target: TargetGimbal,
		Module: ModuleConfig,
		Cmd:    CmdSetSportMode,
		Data:   []byte{boolByte(enabled)},
	}
}

// BuildSetFollowSpeed builds a frame to set the gimbal follow speed.
func BuildSetFollowSpeed(speed uint8) Frame {
	return Frame{
		Target: TargetGimbal,
		Module: ModuleConfig,
		Cmd:    CmdSetFollowSpeed,
		Data:   []byte{speed},
	}
}

// BuildSetCameraVBR builds a frame to toggle Variable Bitrate (true) vs CBR (false).
func BuildSetCameraVBR(vbr bool) Frame {
	return Frame{
		Target: TargetCamera,
		Module: ModuleConfig,
		Cmd:    CmdSetCameraVBR,
		Data:   []byte{boolByte(vbr)},
	}
}

// BuildSetSubStreamSyncRec builds a frame to toggle simultaneous sub-stream recording.
func BuildSetSubStreamSyncRec(enabled bool) Frame {
	return Frame{
		Target: TargetCamera,
		Module: ModuleConfig,
		Cmd:    CmdSetSubStreamSyncRec,
		Data:   []byte{boolByte(enabled)},
	}
}

// BuildSetAutoRecordOnBoot builds a frame to toggle automatic recording on boot.
func BuildSetAutoRecordOnBoot(enabled bool) Frame {
	return Frame{
		Target: TargetGimbal,
		Module: ModuleConfig,
		Cmd:    CmdSetHDMICVBS,
		Data:   []byte{boolByte(enabled)},
	}
}

// BuildSetCameraLabel builds a frame to toggle camera label/watermark overlay.
func BuildSetCameraLabel(enabled bool) Frame {
	return Frame{
		Target: TargetGimbal,
		Module: ModuleConfig,
		Cmd:    CmdSetCameraLabel,
		Data:   []byte{boolByte(enabled)},
	}
}

// BuildSetIRZoomLinkage builds a frame to toggle IR thermal/optical zoom linkage.
func BuildSetIRZoomLinkage(enabled bool) Frame {
	return Frame{
		Target: TargetGimbal,
		Module: ModuleConfig,
		Cmd:    CmdSetIRZoomLinkage,
		Data:   []byte{boolByte(enabled)},
	}
}

// BuildGetGimbalCTLChannels builds a frame to query RC/SBUS/PWM gimbal channel mapping.
func BuildGetGimbalCTLChannels() Frame {
	return Frame{
		Target: TargetGimbal,
		Module: ModuleConfig,
		Cmd:    CmdGetGimbalCTLCh,
	}
}

// BuildACCCalibration builds a frame for 6-face accelerometer calibration actions.
func BuildACCCalibration(action uint8) Frame {
	return Frame{
		Target: TargetGimbal,
		Module: ModuleConfig,
		Cmd:    CmdACCCalibrate,
		Data:   []byte{action},
	}
}

// BuildIMUGyroCalibration builds a frame for IMU/gyroscope calibration actions.
func BuildIMUGyroCalibration(action uint8) Frame {
	return Frame{
		Target: TargetGimbal,
		Module: ModuleConfig,
		Cmd:    CmdIMUGyroCalibrate,
		Data:   []byte{action},
	}
}

// BuildGetCalibrationStatus builds a frame to query gimbal calibration status.
func BuildGetCalibrationStatus() Frame {
	return Frame{
		Target: TargetGimbal,
		Module: ModuleConfig,
		Cmd:    CmdGetCalibStatus,
	}
}
