package view

import (
	"fmt"
	"goatplayer/internal/K"
	"goatplayer/internal/stylist"
	"goatplayer/internal/trace"
	"strings"
)

func PrintFrame(rect *TRect, frame *TFrameStyle, title string) {

}

// 0	up-left
// 1	up-right
// 2	down-left
// 3	down-right
// 4	vertical-left
// 5	vertical-right
// 6	horizontal-up
// 7	horizontal-down
type TFrameStyle struct {
	upLeft         string
	upRight        string
	downLeft       string
	downRight      string
	verticalLeft   string
	verticalRight  string
	horizontalUp   string
	horizontalDown string
}

var (
	FrameHalfBlock    = TFrameStyle{"█", "█", "█", "█", "█", "█", "▀", "▄"}
	FrameBold         = TFrameStyle{"┏", "┓", "┗", "┛", "┃", "┃", "━", "━"}
	FrameLight        = TFrameStyle{"┌", "┐", "└", "┘", "│", "│", "─", "─"}
	FrameDouble       = TFrameStyle{"╔", "╗", "╚", "╝", "║", "║", "═", "═"}
	FrameEmpty        = TFrameStyle{" ", " ", " ", " ", " ", " ", " ", " "}
	FrameLightRounded = TFrameStyle{"╭", "╮", "╰", "╯", "│", "│", "─", "─"}
)

type TRect struct {
	Top    uint16
	Bottom uint16
	Left   uint16
	Right  uint16
}

func (this *TRect) Width() uint16  { return this.Right - this.Left + 1 }
func (this *TRect) Height() uint16 { return this.Bottom - this.Top + 1 }

func MakeFrame(rect TRect, frameStyle *TFrameStyle, title string, style *stylist.GStyle) string {
	trace.Println("MakeFrame")
	if rect.Bottom <= rect.Top || rect.Right <= rect.Left {
		fmt.Println("rect not good", rect)
		return ""
	}
	var height = rect.Bottom - rect.Top + 1
	var width = rect.Right - rect.Left + 1
	var sUp, sDown, sLeft, sRight, sFinal string

	sFinal = style.JustTheColors()

	sLeft += frameStyle.upLeft
	sLeft += MoveLeft(1)
	sLeft += MoveDown(1)
	for range height - 2 {
		sLeft += frameStyle.verticalLeft
		sLeft += MoveLeft(1)
		sLeft += MoveDown(1)
	}
	sLeft += frameStyle.downLeft

	sRight += frameStyle.upRight
	sRight += MoveLeft(1)
	sRight += MoveDown(1)
	for range height - 2 {
		sRight += frameStyle.verticalRight
		sRight += MoveLeft(1)
		sRight += MoveDown(1)
	}
	sRight += frameStyle.downRight

	sUp = strings.Repeat(frameStyle.horizontalUp, int(width-2))
	sDown = strings.Repeat(frameStyle.horizontalDown, int(width-2))

	sFinal += sLeft
	sFinal += sDown

	sFinal += MoveLeft(width - 2)
	sFinal += MoveUp(height - 1)

	sFinal += sUp
	sFinal += sRight
	sFinal += K.DC_RESET

	sFinal += MoveLeft(width - 2)
	sFinal += MoveUp(height - 1)
	if title != "" {
		sFinal += " " + title + " "
	}

	return sFinal
}

func MoveUp(nRows uint16) string    { return fmt.Sprintf("\x1b[%dA", nRows) }
func MoveDown(nRows uint16) string  { return fmt.Sprintf("\x1b[%dB", nRows) }
func MoveLeft(nCols uint16) string  { return fmt.Sprintf("\x1b[%dD", nCols) }
func MoveRight(nCols uint16) string { return fmt.Sprintf("\x1b[%dC", nCols) }
