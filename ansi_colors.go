package lncho

import (
	"fmt"
	"strings"
)

type Color int8   // Color is the type used for all the ANSI colors
type ColorFG int8 // ColorFG is the type used for all the foreground ANSI colors
type ColorBG int8 // ColorBG is the type used for all the background ANSI colors

const (
	COLOR_Black Color = iota
	COLOR_Red
	COLOR_Green
	COLOR_Yellow
	COLOR_Blue
	COLOR_Magenta
	COLOR_Cyan
	COLOR_White

	COLOR_BrightBlack Color = iota + 52
	COLOR_BrightRed
	COLOR_BrightGreen
	COLOR_BrightYellow
	COLOR_BrightBlue
	COLOR_BrightMagenta
	COLOR_BrightCyan
	COLOR_BrightWhite

	COLOR_NONE
)

// ToForeground returns the corrispondent foreground color
func (c Color) ToForeground() ColorFG {
	if c == COLOR_NONE {
		return ColorFG(COLOR_NONE)
	}
	return ColorFG(c + 30)
}

// ToBackground returns the corrispondent background color
func (c Color) ToBackground() ColorBG {
	if c == COLOR_NONE {
		return ColorBG(COLOR_NONE)
	}
	return ColorBG(c + 40)
}

// ansiPrefixStr returns the ansi prefix string (only color)
func ansiPrefixStr(cfg ColorFG, cbg ColorBG) string {
	if cfg == ColorFG(COLOR_NONE) && cbg == ColorBG(COLOR_NONE) {
		return ""
	}

	out := "\033["
	codes := []string{}
	if cbg != ColorBG(COLOR_NONE) {
		codes = append(codes, fmt.Sprintf("%d", cbg))
	}
	if cfg != ColorFG(COLOR_NONE) {
		codes = append(codes, fmt.Sprintf("%d", cfg))
	}
	out += strings.Join(codes, ";")
	out += "m"
	return out
}

// ansiCloser returns the ansi closer string
func ansiCloser() string {
	return "\033[0m"
}
