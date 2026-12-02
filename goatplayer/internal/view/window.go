package view

import (
	"fmt"
	"goatplayer/internal/echo"
	"goatplayer/internal/shareddata"
	sd "goatplayer/internal/shareddata"
	"goatplayer/internal/small/typedef"
	"goatplayer/internal/small/utils"
	"goatplayer/internal/stylist"
	"goatplayer/internal/table"
	"strings"
)

// "Page" is the part of the window that contains the visible lines.
type GWindow struct {
	Top           uint16
	Bottom        uint16
	Title         string
	PaddingTop    uint16
	PaddingBottom uint16
	Lines         table.TLines
	IsFolded      bool
	FirstLineI    uint16
	// ContextCmms, use this when all lines have the same commands.
	ContextCmms []typedef.TCommand
}

func (this *GWindow) Resize() {
}

func (this *GWindow) GetBorderedPage(text string) string {
	var s string
	lines := strings.Split(text, "\n")
	s = this.GetBorderTop(lines[0])
	for _, line := range lines[1 : len(lines)-1] {
		s += this.GetBorderedText(" "+line, nil)
	}
	s += this.GetBorderBottom()
	return s
}

func (this *GWindow) GetBorderTop(title string) string {
	c := stylist.Border.JustTheColors()
	s := fmt.Sprintf("%s╭%s %s%s %s─╮",
		c,
		strings.Repeat("─", int(sd.TermSize.ColsN)-5-len(title)),
		stylist.BorderTitle.JustTheColors(),
		title,
		c)
	return s
}

func (this *GWindow) GetBorderBottom() string {
	c := stylist.Border.JustTheColors()
	s := fmt.Sprintf("%s╰%s╯",
		c,
		strings.Repeat("─", int(sd.TermSize.ColsN-2)))
	return s
}

func GetBorderTop(title string) string {
	c := stylist.Border.JustTheColors()
	s := fmt.Sprintf("%s╭%s %s%s %s─╮",
		c,
		strings.Repeat("─", int(sd.TermSize.ColsN)-5-len(title)),
		stylist.BorderTitle.JustTheColors(),
		title,
		c)
	return s
}

func GetBorderBottom() string {
	c := stylist.Border.JustTheColors()
	s := fmt.Sprintf("%s╰%s╯",
		c,
		strings.Repeat("─", int(sd.TermSize.ColsN-2)))
	return s
}

func (this *GWindow) GetBorderedText(text string, style1 *stylist.GStyle) string {
	if style1 != nil {
		return fmt.Sprintf("%s%s%s", bordino, style1.EchoWidth(sd.TermSize.ColsN-2, text), bordino)
	} else {
		utils.AdjustWidth(&text, sd.TermSize.ColsN-2)
		return fmt.Sprintf("%s%s%s", bordino, text, bordino)
	}
}

func (this *GWindow) GetBorderedTextAlready(text string, style1 *stylist.GStyle) string {
	if style1 != nil {
		return fmt.Sprintf("%s%s%s", bordino, style1.EchoWidth(sd.TermSize.ColsN-2, text), bordino)
	} else {
		utils.AdjustWidth(&text, sd.TermSize.ColsN-2)
		return fmt.Sprintf("%s%s%s", bordino, text, bordino)
	}
}

func GetBorderedEmptyLine() string { return GetBorderedText("", nil) }

func GetBorderedText(text string, style1 *stylist.GStyle) string {
	if style1 != nil {
		return fmt.Sprintf("%s%s%s", bordino, style1.EchoWidth(sd.TermSize.ColsN-2, text), bordino)
	} else {
		utils.AdjustWidth(&text, sd.TermSize.ColsN-2)
		return fmt.Sprintf("%s%s%s", bordino, text, bordino)
	}
}

func (this *GWindow) Height() uint16 {
	return this.Bottom - this.Top + 1
}

func (this *GWindow) GetPageHeight() uint16 {
	return (sd.Rows.Player - 2) - (sd.Rows.Window + 1) + 1 - this.PaddingTop - this.PaddingBottom
}

func (this *GWindow) GetPageWidth() uint16 {
	return shareddata.TermSize.ColsN - 2
}

func (this *GWindow) GetPageTop() uint16 {
	return this.Top + 1 + this.PaddingTop
}

func (this *GWindow) GetPageBottom() uint16 {
	return this.Bottom - 1 - this.PaddingBottom
}

func (this *GWindow) GetLineIndexByTRow(iTRow uint16) uint16 {
	return iTRow - this.GetPageTop() + this.FirstLineI
}

type GText struct {
	GWindow
}

func (this *GText) PrintPage() {
	var emptyLine = stylist.Normal.EchoStyle("", sd.TermSize.ColsN)
	var left uint16 = 0
	var iLine uint16
	var nLines = this.Lines.Len()
	for iTRow := this.GetPageTop(); iTRow <= this.GetPageBottom(); iTRow++ {
		iLine = this.GetLineIndexByTRow(iTRow)
		if iLine < nLines {
			echo.AddStringWithPos(iTRow, left, this.Lines.Sl[iLine].Normal)
		} else {
			echo.AddStringWithPos(iTRow, left, emptyLine)
		}
	}
	var status = fmt.Sprintf(" %02d/%02d ", this.FirstLineI+1, this.Lines.Len())
	echo.AddStringWithPos(this.Bottom, sd.TermSize.ColsN-uint16(len(status))-3, status)
	echo.Flush()
}
