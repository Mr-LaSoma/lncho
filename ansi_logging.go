package lncho

import "fmt"

// LogANSI formats using the default [Logger] formats for its operands,
// adds colors (ANSI terminal only) and writes to the [Logger] output.
//
// example code:
//
//	log := GetInstance()
//	cfg := COLOR_Red
//	cbg := COLOR_Yellow
//	log.LogANSI(LEVEL_Info, cfg.ToForeground(), cbg.ToBackground(), "test ")
//
// output (if you have ANSI terminal the text will be colored):
//
//	:/> \033[31;43m(2006-01-02 15:04:05) [INFO]: test \033[0m:/>
//
// If you are not using the terminal, the background color sometimes reset the foreground color
func (log *Logger) LogANSI(l Level, cfg ColorFG, cbg ColorBG, args ...any) {
	if !log.shouldLog(l) {
		return
	}
	out := log.prefixStr(l)

	fmt.Fprint(log.output, ansiPrefixStr(cfg, cbg), out)
	fmt.Fprint(log.output, fmt.Sprint(args...), ansiCloser())
}

// LogfANSI formats according to a format specifier passed as an argument,
// adds colors (ANSI terminal only) and writes to the [Logger] output.
//
// example code:
//
//	s := "test"
//	log := GetInstance()
//	cfg := COLOR_Red
//	cbg := COLOR_Yellow
//	log.LogfANSI(LEVEL_Info, cfg.ToForeground(), cbg.ToBackground(), "%#s is a %T ", s)
//
// output (if you have ANSI terminal the text will be colored):
//
//	:/> \033[31;43m(2006-01-02 15:04:05) [INFO]: "test" is a string \033[0m:/>
//
// If you are not using the terminal, the background color sometimes reset the foreground color
func (log *Logger) LogfANSI(l Level, cfg ColorFG, cbg ColorBG, format string, args ...any) {
	if !log.shouldLog(l) {
		return
	}
	out := log.prefixStr(l)

	fmt.Fprint(log.output, ansiPrefixStr(cfg, cbg), out)
	fmt.Fprint(log.output, fmt.Sprintf(format, args...), ansiCloser())
}

// LoglnANSI formats using the default [Logger] formats for its operands,
// adds colors (ANSI terminal only)
// and writes to the [Logger] output with a return char at the end ("\n").
//
// example code:
//
//	log := GetInstance()
//	cfg := COLOR_Red
//	cbg := COLOR_Yellow
//	log.Logln(LEVEL_Info, cfg.ToForeground(), cbg.ToBackground(), "test")
//
// output (if you have ANSI terminal the text will be colored):
//
//	:/> \033[31;43m(2006-01-02 15:04:05) [INFO]: test\033[0m
//	:/>
//
// If you are not using the terminal, the background color sometimes reset the foreground color
func (log *Logger) LoglnANSI(l Level, cfg ColorFG, cbg ColorBG, args ...any) {
	if !log.shouldLog(l) {
		return
	}
	out := log.prefixStr(l)

	fmt.Fprint(log.output, ansiPrefixStr(cfg, cbg), out)
	fmt.Fprintln(log.output, fmt.Sprint(args...), ansiCloser())
}

// =================================================== SHORTCUT METHODS ===================================================

// *DEBUG

// DebugANSI logs ansi format (see [LogANSI]) at [LEVEL_Debug], is the syntactic sugar of doing:
//
//	log.LogANSI(LEVEL_Debug, COLOR_Green.ToForeground(), COLOR_NONE.ToBackground(), args...)
func (log *Logger) DebugANSI(args ...any) {
	log.LogANSI(LEVEL_Debug, COLOR_Green.ToForeground(), COLOR_NONE.ToBackground(), args...)
}

// DebugfANSI logs ansi format (see [LogfANSI]) at [LEVEL_Debug], is the syntactic sugar of doing:
//
//	log.LogfANSI(LEVEL_Debug, COLOR_Green.ToForeground(), COLOR_NONE.ToBackground(), format, args...)
func (log *Logger) DebugfANSI(format string, args ...any) {
	log.LogfANSI(LEVEL_Debug, COLOR_Green.ToForeground(), COLOR_NONE.ToBackground(), format, args...)
}

// DebuglnANSI logs ansi format (see [LoglnANSI]) at [LEVEL_Debug], is the syntactic sugar of doing:
//
//	log.LoglnANSI(LEVEL_Debug, COLOR_Green.ToForeground(), COLOR_NONE.ToBackground(), args...)
func (log *Logger) DebuglnANSI(args ...any) {
	log.LoglnANSI(LEVEL_Debug, COLOR_Green.ToForeground(), COLOR_NONE.ToBackground(), args...)
}

// *INFO

// InfoANSI logs ansi format (see [LogANSI]) at [LEVEL_Info], is the syntactic sugar of doing:
//
//	log.LogANSI(LEVEL_Info, COLOR_BrightCyan.ToForeground(), COLOR_NONE.ToBackground(), args...)
func (log *Logger) InfoANSI(args ...any) {
	log.LogANSI(LEVEL_Info, COLOR_BrightCyan.ToForeground(), COLOR_NONE.ToBackground(), args...)
}

// InfofANSI logs ansi format (see [LogfANSI]) at [LEVEL_Info], is the syntactic sugar of doing:
//
//	log.LogfANSI(LEVEL_Info, COLOR_BrightCyan.ToForeground(), COLOR_NONE.ToBackground(), format, args...)
func (log *Logger) InfofANSI(format string, args ...any) {
	log.LogfANSI(LEVEL_Info, COLOR_BrightCyan.ToForeground(), COLOR_NONE.ToBackground(), format, args...)
}

// InfolnANSI logs ansi format (see [LoglnANSI]) at [LEVEL_Info], is the syntactic sugar of doing:
//
//	log.LoglnANSI(LEVEL_Info, COLOR_BrightCyan.ToForeground(), COLOR_NONE.ToBackground(), args...)
func (log *Logger) InfolnANSI(args ...any) {
	log.LoglnANSI(LEVEL_Info, COLOR_BrightCyan.ToForeground(), COLOR_NONE.ToBackground(), args...)
}

// *WARN

// WarnANSI logs ansi format (see [LogANSI]) at [LEVEL_Warn], is the syntactic sugar of doing:
//
//	log.LogANSI(LEVEL_Warn, COLOR_BrightYellow.ToForeground(), COLOR_NONE.ToBackground(), args...)
func (log *Logger) WarnANSI(args ...any) {
	log.LogANSI(LEVEL_Warn, COLOR_BrightYellow.ToForeground(), COLOR_NONE.ToBackground(), args...)
}

// WarnfANSI logs ansi format (see [LogfANSI]) at [LEVEL_Warn], is the syntactic sugar of doing:
//
//	log.LogfANSI(LEVEL_Warn, COLOR_BrightYellow.ToForeground(), COLOR_NONE.ToBackground(), format, args...)
func (log *Logger) WarnfANSI(format string, args ...any) {
	log.LogfANSI(LEVEL_Warn, COLOR_BrightYellow.ToForeground(), COLOR_NONE.ToBackground(), format, args...)
}

// WarnlnANSI logs ansi format (see [LoglnANSI]) at [LEVEL_Warn], is the syntactic sugar of doing:
//
//	log.LoglnANSI(LEVEL_Warn, COLOR_BrightYellow.ToForeground(), COLOR_NONE.ToBackground(), args...)
func (log *Logger) WarnlnANSI(args ...any) {
	log.LoglnANSI(LEVEL_Warn, COLOR_BrightYellow.ToForeground(), COLOR_NONE.ToBackground(), args...)
}

// *ERROR

// ErrorANSI logs ansi format (see [LogANSI]) at [LEVEL_Error], is the syntactic sugar of doing:
//
//	log.LogANSI(LEVEL_Error, COLOR_Red.ToForeground(), COLOR_NONE.ToBackground(), args...)
func (log *Logger) ErrorANSI(args ...any) {
	log.LogANSI(LEVEL_Error, COLOR_Red.ToForeground(), COLOR_NONE.ToBackground(), args...)
}

// ErrorfANSI logs ansi format (see [LogfANSI]) at [LEVEL_Error], is the syntactic sugar of doing:
//
//	log.LogfANSI(LEVEL_Error, COLOR_Red.ToForeground(), COLOR_NONE.ToBackground(), format, args...)
func (log *Logger) ErrorfANSI(format string, args ...any) {
	log.LogfANSI(LEVEL_Error, COLOR_Red.ToForeground(), COLOR_NONE.ToBackground(), format, args...)
}

// ErrorlnANSI logs ansi format (see [LoglnANSI]) at [LEVEL_Error], is the syntactic sugar of doing:
//
//	log.LoglnANSI(LEVEL_Error, COLOR_Red.ToForeground(), COLOR_NONE.ToBackground(), args...)
func (log *Logger) ErrorlnANSI(args ...any) {
	log.LoglnANSI(LEVEL_Error, COLOR_Red.ToForeground(), COLOR_NONE.ToBackground(), args...)
}

// *FATAL

// FatalANSI logs ansi format (see [LogANSI]) at [LEVEL_Fatal], is the syntactic sugar of doing:
//
//	log.LogANSI(LEVEL_Fatal, COLOR_White.ToForeground(), COLOR_Red.ToBackground(), args...)
func (log *Logger) FatalANSI(args ...any) {
	log.LogANSI(LEVEL_Fatal, COLOR_White.ToForeground(), COLOR_Red.ToBackground(), args...)
}

// FatalfANSI logs ansi format (see [LogfANSI]) at [LEVEL_Fatal], is the syntactic sugar of doing:
//
//	log.LogfANSI(LEVEL_Fatal, COLOR_White.ToForeground(), COLOR_Red.ToBackground(), format, args...)
func (log *Logger) FatalfANSI(format string, args ...any) {
	log.LogfANSI(LEVEL_Fatal, COLOR_White.ToForeground(), COLOR_Red.ToBackground(), format, args...)
}

// FatallnANSI logs ansi format (see [LoglnANSI]) at [LEVEL_Fatal], is the syntactic sugar of doing:
//
//	log.LoglnANSI(LEVEL_Fatal, COLOR_White.ToForeground(), COLOR_Red.ToBackground(), args...)
func (log *Logger) FatallnANSI(args ...any) {
	log.LoglnANSI(LEVEL_Fatal, COLOR_White.ToForeground(), COLOR_Red.ToBackground(), args...)
}
