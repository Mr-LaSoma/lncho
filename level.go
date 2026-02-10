package lncho

import (
	"fmt"
)

// Level is used to decide if a message
// should or shouldn't be logged
type Level int8

const (
	LEVEL_Debug Level = (iota - 1) * 4
	LEVEL_Info
	LEVEL_Warn
	LEVEL_Error
	LEVEL_Fatal
)

// levelStr is used for String method
var levelStr = map[Level]string{
	LEVEL_Debug: "DEBUG",
	LEVEL_Info:  "INFO",
	LEVEL_Warn:  "WARN",
	LEVEL_Error: "ERROR",
	LEVEL_Fatal: "FATAL",
}

// String returns the formatted string
// version of the level
func (l Level) String() string {
	if str, ok := levelStr[l]; ok {
		return "[" + str + "]"
	}
	return fmt.Sprintf("[UNKNOWN(%d)]", int8(l))
}
