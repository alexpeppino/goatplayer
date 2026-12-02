package ctlseqs

import (
	"fmt"
	"goatplayer/internal/K"
	"os"
	"strings"
)

const (
	ERASE_TO_RIGHT      = "\x1b[0K"
	ERASE_TO_LEFT       = "\x1b[1K"
	ALT_SCREEN_ON       = "\x1b[?1049h"
	ALT_SCREEN_OFF      = "\x1b[?1049l"
	MOVE_UP             = "\x1b[%dA"
	MOVE_DOWN           = "\x1b[%dB"
	MOVE_LEFT           = "\x1b[%dD"
	MOVE_RIGHT          = "\x1b[%dC"
	MOUSE_ON            = "\x1b[?1000;1006;1015h"
	MOUSE_OFF           = "\x1b[?1000;1006;1015l"
	MOUSE_TRACKING_ON   = "\x1b[?1002h"
	MOUSE_TRACKING_OFF  = "\x1b[?1002l"
	TPUT_SC             = "\x1b7"
	TPUT_RC             = "\x1b8"
	TPUT_CIVIS          = "\x1b[?25l"
	TPUT_CNORM          = "\x1b[?12l\x1b[?25h"
	KEYB_ESC            = "\x1b"
	KEYB_CSI            = "\x1b["
	KEYB_OSC            = "\x1b]"
	tputScCivis         = "\x1b7\x1b[?25l"
	tputRcCnorm         = "\x1b8\x1b[?12l\x1b[?25h"
	TPUT_EL             = "\x1b[K" // erase line
	TPUT_CUP_INIT       = "\x1b[57;1H"
	TPUT_CLEAR          = "\x1b[H\x1b[2J\x1b[3J"
	CLR                 = "\x1b[38;5;%d;48;5;%dm" // color
	TPUT__ALTSCREEN_ON  = "\x1b[?1049h"
	TPUT__ALTSCREEN_OFF = "\x1b[?1049l"
	GET_TERM_SIZE       = "\x1b[18t"
	REPORT_CURSOR_POS   = "\x1b[?6n"
	// TPUT_EL1      = "\x1b[1K" // erase line to beginning
)

func ClearScreen()                   { fmt.Printf("%s%s", K.DC_RESET, TPUT_CLEAR) }
func SetCursorPos(iRow, iCol uint16) { fmt.Printf("\x1b[%d;%dH", iRow+1, iCol+1) }
func SetCursorNormal()               { fmt.Print(TPUT_CNORM) }
func SetCursorInvisible()            { fmt.Print(TPUT_CIVIS) }
func SaveCursor()                    { fmt.Print(TPUT_SC) }
func RestoreCursor()                 { fmt.Print(TPUT_RC) }
func SetTermTitle(s string) {
	fmt.Printf("%s0;%s\007", KEYB_OSC, s)
}
func TputCNorm()                        { fmt.Print(TPUT_CNORM) }
func TputCivis()                        { fmt.Print(TPUT_CIVIS) }
func MouseOn()                          { fmt.Print(MOUSE_ON) }
func MouseOff()                         { fmt.Print(MOUSE_OFF) }
func EraseToRight()                     { fmt.Print(ERASE_TO_RIGHT) }
func EraseToLeft()                      { fmt.Print(ERASE_TO_LEFT) }
func AltScreenOn()                      { fmt.Print(ALT_SCREEN_ON) }
func AltScreenOff()                     { fmt.Print(ALT_SCREEN_OFF) }
func MoveUp(nRows uint16)               { fmt.Printf(MOVE_UP, nRows) }
func MoveDown(nRows uint16)             { fmt.Printf(MOVE_DOWN, nRows) }
func MoveLeft(nRows uint16)             { fmt.Printf(MOVE_LEFT, nRows) }
func MoveRight(nRows uint16)            { fmt.Printf(MOVE_RIGHT, nRows) }
func EchoMoveUp(nRows uint16) string    { return fmt.Sprintf(MOVE_UP, nRows) }
func EchoMoveDown(nRows uint16) string  { return fmt.Sprintf(MOVE_DOWN, nRows) }
func EchoMoveLeft(nRows uint16) string  { return fmt.Sprintf(MOVE_LEFT, nRows) }
func EchoMoveRight(nRows uint16) string { return fmt.Sprintf(MOVE_RIGHT, nRows) }

// GetCursorPosition returns row and col numbers
func GetCursorPosition() (uint16, uint16) {
	var (
		s        string
		b        []byte
		row, col uint16
	)
	b = make([]byte, 20)
	fmt.Print(REPORT_CURSOR_POS)
	le, _ := os.Stdin.Read(b)
	s = string(b[0:le])
	// fmt.Printf("string: %q (%d)\n", s, len(s))
	i1 := strings.Index(s, ";")
	i2 := strings.LastIndex(s, ";")
	// fmt.Printf("i1 %d i2 %d", i1, i2)
	fmt.Sscanf(s[3:i1], "%d", &row)
	fmt.Sscanf(s[i1+1:i2], "%d", &col)
	// fmt.Printf("-- %d %d --\n", row, col)
	return row - 1, col - 1
	// response: "\x1b [ ? r ; c ; 1R"
}
