package view

import (
	"fmt"
	"goatplayer/internal/K"
	"goatplayer/internal/stylist"
)

var bordino string

func SetBordino() {
	bordino = GetBordino()
}

func GetBordino() string {
	color := stylist.Border.JustTheColors()
	return fmt.Sprintf("%s│%s", color, K.DC_RESET)
}

// func printHorBorderTopOld(title string) {
// 	style.Border.PrintfLn("╭%s %s ─╮", strings.Repeat("─", int(Term.ColsN)-5-len(title)), title)
// }

// func PrintHorBorderBottom() {
// 	style.Border.PrintfLn("╰%s╯", strings.Repeat("─", int(Term.ColsN-2)))
// }

// PrintBorderedText prints the bordered text. It adjusts the text len.
// func PrintBorderedText(text string, style1 *style.GStyle) {
// 	fmt.Println(GetBorderedText(text, style1))
// }

// func PrintBorderedPage(text string, stye1 *style.GStyle) {
// 	lines := strings.Split(text, "\n")
// 	printHorBorderTop(lines[0])
// 	for _, line := range lines[1 : len(lines)-1] {
// 		PrintBorderedText(" "+line, stye1)
// 	}
// 	PrintHorBorderBottom()
// }

// func PrintOnlyVertBorders() {
// 	style.Border.PrintfLn("│%s│", strings.Repeat(" ", int(Term.ColsN-2)))
// }

// func printHorBorderTop(title string) {
// 	style.Border.PrintfLn("╭%s %s%s %s─╮",
// 		strings.Repeat("─", int(Term.ColsN)-5-len(title)),
// 		style.BorderTitle.JustTheColors(),
// 		title,
// 		style.Border.JustTheColors())
// }
