package view

import (
	"fmt"
	"goatplayer/internal/K"
	"goatplayer/internal/echo"
	sd "goatplayer/internal/shareddata"
	"goatplayer/internal/stylist"
	"strings"
)

func PrintRoutineShort(text string) {
	stylist.Routine.PrintfLn("  %s", text)
	// utils.Ln(1)
}

func MakeHeader(text string) string {
	return stylist.Normal_Routine.EchoStyle("  "+text, sd.TermSize.ColsN)
}

func MakeHeaderFirstSegment(text string) string {
	return stylist.Normal_Routine.EchoStyle("  "+text, 0)
}

func MakeHeaderSegment(text string, width uint16) string {
	return stylist.Normal_Routine.EchoStyle(text, width)
}

// PrintHeaderAS, text is colored inside here.
func PrintHeaderAS(text *string) {
	iRow := sd.Rows.Procedure

	echo.AddStringWithRowI(iRow, GetHorHalfbTop(stylist.RoutineHalf))
	echo.AddStringWithRowI(iRow+1, stylist.Normal_Routine.EchoStyle("", sd.TermSize.ColsN))
	echo.AddStringWithRowI(iRow+1, *text)
	// echo.AddStringWithPos(i+1, 0, style.Routine.EchoWidth(sd.TermSize.ColsN, "  "+text))
	echo.AddStringWithRowI(iRow+2, GetHorHalfbBottom(stylist.RoutineHalf))
	echo.FlushRestoringCursor()
}

func PrintHeaderNS(text string) {
	fmt.Println()
	fmt.Println(stylist.Config_Routine.EchoStyle(text, sd.TermSize.ColsN))
}

func GetHorHalfbTop(stye1 *stylist.GStyle) string {
	hb := K.CHAR_LOWER_HALF_BLOCK
	s := stye1.JustTheColors()
	s += strings.Repeat(hb, int(sd.TermSize.ColsN))
	s += K.DC_RESET
	return s
}

func GetHorHalfbBottom(stye1 *stylist.GStyle) string {
	hb := K.CHAR_UPPER_HALF_BLOCK
	s := stye1.JustTheColors()
	s += strings.Repeat(hb, int(sd.TermSize.ColsN))
	s += K.DC_RESET
	return s
}

// func printHorHalfbBottom(stye1 *style.GStyle) {
// 	hb := K.CHAR_LOWER_HALF_BLOCK
// 	stye1.PrintfLn("%s", strings.Repeat(hb, int(sd.TermSize.ColsN)))
// }

// func printHorHalfbTop(stye1 *style.GStyle) {
// 	hb := K.CHAR_UPPER_HALF_BLOCK
// 	stye1.PrintfLn("%s", strings.Repeat(hb, int(sd.TermSize.ColsN)))
// }
