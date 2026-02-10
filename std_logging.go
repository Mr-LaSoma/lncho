package lncho

import (
	"fmt"
	"time"
)

// prefixStr returns the prefix [Logger] string.
//
// example code:
//
//	log := GetInstance()
//	fmt.println(log.prefixStr(LEVEL_Info))
//
// output:
//
//	:/> (2006-01-02 15:04:05) [INFO]:
//	:/>
func (log *Logger) prefixStr(l Level) string {
	out := ""
	if log.timestamp {
		out += "(" + time.Now().Format("2006-01-02 15:04:05") + ") "
	}

	out += l.String() + ": "
	return out
}

// Log formats using the default [Logger] formats for its operands
// and writes to the [Logger] output.
//
// example code:
//
//	log := GetInstance()
//	log.Log(LEVEL_Info, "test ")
//
// output:
//
//	:/> (2006-01-02 15:04:05) [INFO]: test :/>
func (log *Logger) Log(l Level, args ...any) {
	if !log.shouldLog(l) {
		return
	}
	out := log.prefixStr(l)

	fmt.Fprint(log.output, out)
	fmt.Fprint(log.output, args...)
}

// Logf formats according to a format specifier passed as an argument
// and writes to the [Logger] output.
//
// example code:
//
//	s := "test"
//	log := GetInstance()
//	log.Logf(LEVEL_Info, "%#s is a %T ", s)
//
// output:
//
//	:/> (2006-01-02 15:04:05) [INFO]: "test" is a string :/>
func (log *Logger) Logf(l Level, format string, args ...any) {
	if !log.shouldLog(l) {
		return
	}
	out := log.prefixStr(l)

	fmt.Fprint(log.output, out)
	fmt.Fprintf(log.output, format, args...)
}

// Logln formats using the default [Logger] formats for its operands
// and writes to the [Logger] output with a return char at the end ("\n").
//
// example code:
//
//	log := GetInstance()
//	log.Logln(LEVEL_Info, "test")
//
// output:
//
//	:/> (2006-01-02 15:04:05) [INFO]: test
//	:/>
func (log *Logger) Logln(l Level, args ...any) {
	if !log.shouldLog(l) {
		return
	}
	out := log.prefixStr(l)

	fmt.Fprint(log.output, out)
	fmt.Fprintln(log.output, args...)
}

// =================================================== SHORTCUT METHODS ===================================================

// *DEBUG

// Debug logs (see [Log]) at [LEVEL_Debug], is the syntactic sugar of doing:
//
//	log.Log(LEVEL_Debug, args...)
func (log *Logger) Debug(args ...any) { log.Log(LEVEL_Debug, args...) }

// Debugf logs (see [Logf]) at [LEVEL_Debug], is the syntactic sugar of doing:
//
//	log.Logf(LEVEL_Debug, format, args...)
func (log *Logger) Debugf(format string, args ...any) { log.Logf(LEVEL_Debug, format, args...) }

// Debugln logs (see [Logln]) at [LEVEL_Debug], is the syntactic sugar of doing:
//
//	log.Logln(LEVEL_Debug, args...)
func (log *Logger) Debugln(args ...any) { log.Logln(LEVEL_Debug, args...) }

// *INFO

// Info logs (see [Log]) at [LEVEL_Info], is the syntactic sugar of doing:
//
//	log.Log(LEVEL_Info, args...)
func (log *Logger) Info(args ...any) { log.Log(LEVEL_Info, args...) }

// Infof logs (see [Logf]) at [LEVEL_Info], is the syntactic sugar of doing:
//
//	log.Logf(LEVEL_Info, format, args...)
func (log *Logger) Infof(format string, args ...any) { log.Logf(LEVEL_Info, format, args...) }

// Infoln logs (see [Logln]) at [LEVEL_Info], is the syntactic sugar of doing:
//
//	log.Logln(LEVEL_Info, args...)
func (log *Logger) Infoln(args ...any) { log.Logln(LEVEL_Info, args...) }

// *WARN

// Warn logs (see [Log]) at [LEVEL_Warn], is the syntactic sugar of doing:
//
//	log.Log(LEVEL_Warn, args...)
func (log *Logger) Warn(args ...any) { log.Log(LEVEL_Warn, args...) }

// Warnf logs (see [Logf]) at [LEVEL_Warn], is the syntactic sugar of doing:
//
//	log.Logf(LEVEL_Warn, format, args...)
func (log *Logger) Warnf(format string, args ...any) { log.Logf(LEVEL_Warn, format, args...) }

// Warnln logs (see [Logln]) at [LEVEL_Warn], is the syntactic sugar of doing:
//
//	log.Logln(LEVEL_Warn, args...)
func (log *Logger) Warnln(args ...any) { log.Logln(LEVEL_Warn, args...) }

// *ERROR

// Error logs (see [Log]) at [LEVEL_Error], is the syntactic sugar of doing:
//
//	log.Log(LEVEL_Error, args...)
func (log *Logger) Error(args ...any) { log.Log(LEVEL_Error, args...) }

// Errorf logs (see [Logf]) at [LEVEL_Error], is the syntactic sugar of doing:
//
//	log.Logf(LEVEL_Error, format, args...)
func (log *Logger) Errorf(format string, args ...any) { log.Logf(LEVEL_Error, format, args...) }

// Errorln logs (see [Logln]) at [LEVEL_Error], is the syntactic sugar of doing:
//
//	log.Logln(LEVEL_Error, args...)
func (log *Logger) Errorln(args ...any) { log.Logln(LEVEL_Error, args...) }

// *FATAL

// Fatal logs (see [Log]) at [LEVEL_Fatal], is the syntactic sugar of doing:
//
//	log.Log(LEVEL_Fatal, args...)
func (log *Logger) Fatal(args ...any) { log.Log(LEVEL_Fatal, args...) }

// Fatalf logs (see [Logf]) at [LEVEL_Fatal], is the syntactic sugar of doing:
//
//	log.Logf(LEVEL_Fatal, format, args...)
func (log *Logger) Fatalf(format string, args ...any) { log.Logf(LEVEL_Fatal, format, args...) }

// Fatalln logs (see [Logln]) at [LEVEL_Fatal], is the syntactic sugar of doing:
//
//	log.Logln(LEVEL_Fatal, args...)
func (log *Logger) Fatalln(args ...any) { log.Logln(LEVEL_Fatal, args...) }
