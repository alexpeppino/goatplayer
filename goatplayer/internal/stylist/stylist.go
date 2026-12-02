package stylist

import (
	"fmt"
	"goatplayer/internal/K"
	"goatplayer/internal/small/utils"
	"goatplayer/internal/term/ctlseqs"
	"strings"
)

type GStyle struct {
	TextColor *GTrueColor
	BackColor *GTrueColor
	Align     K.EAlignment
	FontStyle string
}

func newStyle(text, back *GTrueColor, fontStyle string, align K.EAlignment) *GStyle {
	var this GStyle
	this.TextColor = text
	this.BackColor = back
	this.FontStyle = fontStyle
	this.Align = align
	return &this
}

var (
	Normal              = newStyle(Colors.NormalFg, nil, "", K.ALIGN_LEFT)
	NormalRight         = newStyle(Colors.NormalFg, nil, "", K.ALIGN_RIGHT)
	NormalSel           = newStyle(Colors.NormalFg, Colors.SelectedBg, "", K.ALIGN_LEFT)
	NormalLightRight    = newStyle(Colors.NormalLightFg, nil, "", K.ALIGN_RIGHT)
	NormalLightSelRight = newStyle(Colors.NormalLightFg, Colors.SelectedBg, "", K.ALIGN_RIGHT)
	NormalLight         = newStyle(Colors.NormalLightFg, nil, "", K.ALIGN_LEFT)
	NormalLightSel      = newStyle(Colors.NormalLightFg, Colors.SelectedBg, "", K.ALIGN_LEFT)
	NormalLightSel2     = newStyle(Colors.NormalLightFg, Colors.BlackBg, "", K.ALIGN_LEFT)
	ArgName             = newStyle(Colors.ArgName, nil, "", K.ALIGN_LEFT)
	ArgNameSel          = newStyle(Colors.ArgName, Colors.SelectedBg, "", K.ALIGN_LEFT)

	Playing    = newStyle(Colors.Yellow, nil, "", K.ALIGN_LEFT)
	PlayingSel = newStyle(Colors.Yellow, Colors.SelectedBg, "", K.ALIGN_LEFT)
	Freq10     = newStyle(Colors.NormalLightFg, nil, K.DC_BOLD, K.ALIGN_LEFT)
	Freq10Sel  = newStyle(Colors.NormalLightFg, Colors.SelectedBgBlue, K.DC_BOLD, K.ALIGN_LEFT)

	SelBold            = newStyle(Colors.NormalFg, Colors.SelectedBg, K.DC_BOLD, K.ALIGN_LEFT)
	NormalBold         = newStyle(Colors.NormalFg, nil, K.DC_BOLD, K.ALIGN_LEFT)
	NormalBoldSel      = newStyle(Colors.NormalFg, Colors.SelectedBg, K.DC_BOLD, K.ALIGN_LEFT)
	NormalBoldRight    = newStyle(Colors.NormalFg, nil, K.DC_BOLD, K.ALIGN_RIGHT)
	NormalBoldSelRight = newStyle(Colors.NormalFg, Colors.SelectedBg, K.DC_BOLD, K.ALIGN_RIGHT)
	NormalIta          = newStyle(Colors.NormalFg, nil, K.DC_ITALIC, K.ALIGN_LEFT)

	FolderBoldItalic = newStyle(Colors.Folder1Fg, nil, K.DC_BOLD_ITALIC, K.ALIGN_LEFT)
	FolderItalic     = newStyle(Colors.Folder1Fg, nil, K.DC_ITALIC, K.ALIGN_LEFT)
	FolderItalicSel  = newStyle(Colors.Folder1Fg, Colors.SelectedBg, K.DC_ITALIC, K.ALIGN_LEFT)

	Settings    = newStyle(Colors.Folder1Fg, nil, "", K.ALIGN_LEFT)
	Timing      = newStyle(Colors.RedFg, nil, "", K.ALIGN_RIGHT)
	TimingSel   = newStyle(Colors.RedFg, Colors.SelectedBg, "", K.ALIGN_RIGHT)
	TimingSel2  = newStyle(Colors.RedFg, Colors.BlackBg, "", K.ALIGN_LEFT)
	Border      = newStyle(Colors.DarkGrey, nil, "", K.ALIGN_LEFT)
	BorderTitle = newStyle(Colors.TitleGrey, nil, "", K.ALIGN_LEFT)

	Normal_Routine  = newStyle(Colors.NormalFg, Colors.RoutineBg, "", K.ALIGN_LEFT)
	ArgName_Routine = newStyle(Colors.ArgName, Colors.RoutineBg, "", K.ALIGN_LEFT)
	Playing_Routine = newStyle(Colors.Yellow, Colors.RoutineBg, "", K.ALIGN_LEFT)
	Config_Routine  = newStyle(Colors.Rossino, nil, K.DC_BOLD, K.ALIGN_LEFT)
	Routine         = newStyle(Colors.NormalBg, Colors.WhiteBg, K.DC_BOLD, K.ALIGN_LEFT)
	RoutineHalf     = newStyle(Colors.RoutineBg, nil, "", K.ALIGN_LEFT)

	ProgressBar1 = newStyle(Colors.ProgressBar1, nil, "", K.ALIGN_LEFT)
	ProgressBar2 = newStyle(Colors.ProgressBar2, nil, "", K.ALIGN_LEFT)
	ProgressBar3 = newStyle(Colors.ProgressBar1, Colors.ProgressBar2, "", K.ALIGN_LEFT)

	RoutineDash = newStyle(Colors.RoutineDash, nil, "", K.ALIGN_LEFT)
)

type TSegment struct {
	Text  string
	Style *GStyle
	Width uint16
}

// EchoSliceUntilWidth composes the colored string appending each char of the segments until theWidth is reached. It fills with spaces at the end.
func EchoSliceUntilWidth(segments *[]TSegment, theWidth uint16) string {
	var width uint16
	var text string
	var segment *TSegment
	for i := range len(*segments) {
		segment = &(*segments)[i]
		text += segment.Style.JustTheColors()
		text += segment.Style.FontStyle
		for _, ru := range []rune(segment.Text) {
			text += string(ru)
			width++
			if width == theWidth {
				text += K.DC_RESET
				return text
			}
		}
		text += K.DC_RESET
	}
	if width < theWidth {
		text += segment.Style.JustTheColors()
		text += strings.Repeat(" ", int(theWidth-width))
	}
	text += K.DC_RESET
	return text
}

func EchoSliceColumns(segments *[]TSegment, addBordino bool) string {
	var text string
	var segment *TSegment
	var bordino string
	if addBordino {
		bordino = Border.EchoStyle("│", 0)
		text += bordino
	}

	for i := range len(*segments) {
		segment = &(*segments)[i]
		if segment.Style != nil {
			text += segment.Style.EchoStyle(segment.Text, segment.Width)
		} else {
			text += segment.Text
		}
	}

	if addBordino {
		text += bordino
	}
	text += K.DC_RESET
	return text
}

// EchoStyle prepares the final string considering all parameters.
func (this *GStyle) EchoStyle(s string, width uint16) string {
	var em string
	colors := this.JustTheColors()
	// s = strings.TrimSpace(s)
	if width > 0 {
		utils.AdjustWidthSeparated(&s, &em, width)
		em = fmt.Sprintf("%s%s%s", colors, em, K.FONT_RESET)
	}
	s = fmt.Sprintf("%s%s%s%s", colors, this.FontStyle, s, K.FONT_RESET)
	if this.Align == K.ALIGN_LEFT {
		return s + em
	} else {
		return em + s
	}
}

// EchoStyleSimple: don't use with fontstyle underlined or inherited colors (use EchoStyle instead).
func (this *GStyle) EchoStyleSimple(s string, width uint16) string {
	utils.AdjustWidthAligned(&s, width, this.Align)
	return fmt.Sprintf("%s%s%s%s", this.JustTheColors(), this.FontStyle, s, K.FONT_RESET)
}

// EchoStyleFormatOnly adds a blank before and after. Doesn't change the width.
func (this *GStyle) EchoStyleFormatOnly(s string, addBlank bool) string {
	if addBlank {
		s = " " + s + " "
	}
	return fmt.Sprintf("%s%s%s%s", this.JustTheColors(), this.FontStyle, s, K.FONT_RESET)
}

// EchoTwoStyles when there are two styles in the same text.
func (this *GStyle) EchoTwoStyles(s, right string, width uint16, otherStyle *GStyle) string {
	var leRight = utils.RuneLen(&right)
	s1 := this.EchoStyle(s, width-leRight)
	s2 := otherStyle.EchoStyle(right, leRight)
	return s1 + s2
}

// JustTheColors returns only the echo of the colors.
func (this *GStyle) JustTheColors() string {
	var color string
	if this.TextColor != nil {
		color += this.TextColor.EchoFg()
	}
	if this.BackColor != nil {
		color += this.BackColor.EchoBg()
	}
	return color
	// return fmt.Sprintf("\x1b[38;2;%d;%d;%d;48;2;%d;%d;%dm", this.TextColor.Red, this.TextColor.Green, this.TextColor.Blue, this.BackColor.Red, this.BackColor.Green, this.BackColor.Blue)
}

func StyleBold(s string) string {
	return K.DC_BOLD + s + K.DC_RESET
}

func StyleItalic(s string) string {
	return K.DC_ITALIC + s + K.DC_RESET
}

func StyleUnderline(s string) string {
	return K.DC_UNDERLINE + s + K.DC_RESET
}

// Printf uses EraseToRight.
func (this *GStyle) Printf(format string, a ...any) {
	var color string
	if this.TextColor != nil {
		color += this.TextColor.EchoFg()
	}
	if this.BackColor != nil {
		color += this.BackColor.EchoBg()
	}
	if this.FontStyle != "" {
		color += this.FontStyle
	}
	fmt.Print(color)
	fmt.Printf(format, a...)
	ctlseqs.EraseToRight()
	fmt.Print(K.DC_RESET)
}

// EchoWidth does not consider the alignment.
func (this *GStyle) EchoWidth(width uint16, s string) string {
	utils.AdjustWidth(&s, width)
	var color string
	if this.TextColor != nil {
		color += this.TextColor.EchoFg()
	}
	if this.BackColor != nil {
		color += this.BackColor.EchoBg()
	}
	if this.FontStyle != "" {
		color += this.FontStyle
	}
	color += s
	color += K.DC_RESET
	return color
}

func (this *GStyle) PrintfLn(format string, a ...any) {
	this.Printf(format, a...)
	fmt.Println()
}
