package toolutil

import "time"

const (
	MaxReadBytes   = 512 * 1024
	MaxReadLines   = 2000
	MaxGlobResults = 500
	MaxGrepOutput  = 64 * 1024
	MaxShellOutput = 256 * 1024
	ShellTimeout   = 60 * time.Second
)
