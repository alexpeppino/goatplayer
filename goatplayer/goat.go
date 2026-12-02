package main

import (
	"fmt"
	"goatplayer/internal/K"
	"goatplayer/internal/echo"
	sd "goatplayer/internal/shareddata"
	"goatplayer/internal/small/json"
	"goatplayer/internal/small/typedef"
	"goatplayer/internal/small/utils"
	"goatplayer/internal/stylist"
	"goatplayer/internal/table"
	"goatplayer/internal/trace"
	"goatplayer/internal/view"
)

type iGoat interface {
	execCommandLine()
	openContext()
	terminate()
	makeSelActiveLine(*table.TLine) string
	makeActiveLine(*table.TLine) string
	prepare(bool)
}

// Goat.
// use Window.Lines.SelectedActive to store the text for the contextual menu.
// when a command is called by the goat or by the key bindings goat, if the command calls printWindow... the command must know if the caller is itself or the key bindings goat. use active goat to know that.
type Goat struct {
	name            string
	cmms            []typedef.TCommand
	outer           iGoat
	window          view.GWindow
	keys            table.TKeys
	t               string // used by trace
	header          string // used in the header
	title           string // title is set from the goat if it has to be used instead of the 'name index/len' format from printWindow.
	capitalizedName string
}

var (
	allGoats []*Goat
	mpGoats  = make(map[string]*Goat)
)

func (this *Goat) ini(name string) {
	this.name = name
	this.capitalizedName = utils.Capitalize(name)
	this.t = name + " goat,"
	this.addCommands()
	allGoats = append(allGoats, this)
	mpGoats[name] = this
}

// PrepareWithStrings prepares keys and lines and prints the window.
func (this *Goat) PrepareWithStrings(sl []string) {
	var iLine uint16
	this.keys.Sl = nil
	this.window.Lines.Sl = nil
	this.keys.SelectedI = 0
	this.window.Lines.SelectedI = 0
	this.keys.ActiveI = K.UNSET
	for _, s := range sl {
		this.keys.Append(&table.TKey{Value: s, LineI: iLine})
		this.window.Lines.Append(&table.TLine{
			Text:     s,
			Normal:   this.window.GetBorderedText(s, stylist.Normal),
			Selected: this.window.GetBorderedText(s, stylist.NormalSel),
			KeyI:     iLine,
		})
		iLine++
	}
	this.printWindow()
}

func (this *Goat) setActiveAndPrint() {
	activeGoat = this
	this.printWindow()
}

func (this *Goat) makeActiveLine(line *table.TLine) string {
	return view.GetBorderedText(line.Text, stylist.NormalBold)
}

func (this *Goat) makeSelActiveLine(line *table.TLine) string {
	return view.GetBorderedText(line.Text, stylist.SelBold)
}

func (this *Goat) printEmptyPage() {
	trace.Printf("goat, print empty page for '%s'", this.name)
	var (
		iTRow     uint16
		emptyLine = view.GetBorderedEmptyLine()
	)

	for iTRow = sd.Rows.Window + 1; iTRow <= sd.Rows.Player-3; iTRow++ {
		echo.AddStringWithRowI(iTRow, emptyLine)
	}
	echo.FlushRestoringCursor()
}

func (this *Goat) printWindow() {
	trace.Printf("goat, print window for '%s'", this.name)
	var (
		iTRow uint16
	)
	var title string
	if this.title == "" {
		title = fmt.Sprintf("%d/%d", this.keys.SelectedI+1, this.keys.Len())
	} else {
		title = this.title
	}
	view.PrintHeaderAS(&this.header)
	echo.AddStringWithRowI(sd.Rows.Window, view.GetBorderTop(title))
	emptyLine := view.GetBorderedEmptyLine()
	tRowOffset := sd.Rows.Window + 1

	var limitRow uint16
	if this == &equsetEditorGoat.Goat && !equsetEditorGoat.simple {
		limitRow = sd.Rows.Window + 32
	} else {
		limitRow = sd.Rows.Player - 2
	}

	for iTRow = sd.Rows.Window + 1; iTRow <= limitRow; iTRow++ {
		// iLine = getLineIndexByTRow(iTRow)
		// audiof = &af.Sl[count]
		iLine := iTRow - tRowOffset + this.window.FirstLineI
		// trace.Print("iTRow: %d, iLine: %d, active: %d", iTRow, iLine, this.Keys.ActiveI)
		if iLine >= this.window.Lines.Len() {
			echo.AddStringWithRowI(iTRow, emptyLine)
		} else {
			line := this.window.Lines.Get(iLine)
			if !line.IsFolder {
				if line.KeyI == this.keys.SelectedI {
					if line.KeyI == this.keys.ActiveI {
						echo.AddStringWithRowI(iTRow, this.outer.makeSelActiveLine(line))
					} else {
						echo.AddStringWithRowI(iTRow, this.window.Lines.Sl[iLine].Selected)
					}
				} else {
					if line.KeyI == this.keys.ActiveI {
						echo.AddStringWithRowI(iTRow, this.outer.makeActiveLine(line))
					} else {
						echo.AddStringWithRowI(iTRow, this.window.Lines.Sl[iLine].Normal)
					}
				}
			} else {
				echo.AddStringWithRowI(iTRow, this.window.Lines.Sl[iLine].Normal)
			}
		}
	}
	echo.AddStringWithRowI(sd.Rows.Player-1, view.GetBorderBottom())
	echo.FlushRestoringCursor()
}

func (this *Goat) openContext() {
	if len(this.window.ContextCmms) > 0 {
		// If there are contextual commands
		contextGoat.newTask(this, &this.window.ContextCmms, view.MakeHeader(this.window.Lines.GetSelected().SelectedActive))
		contextGoat.setActiveAndPrint()
	}
}

func (this *Goat) NextPage() {
	linesN := this.window.Lines.Len()
	firstI := this.window.FirstLineI
	pageH := this.window.GetPageHeight()
	if firstI+pageH < linesN {
		this.window.FirstLineI += pageH
		this.keys.SelectedI = this.window.FirstLineI
		this.printWindow()
	}
}

func (this *Goat) PrevPage() {
	firstI := this.window.FirstLineI
	pageH := this.window.GetPageHeight()
	if firstI > pageH {
		this.window.FirstLineI -= pageH
		this.keys.SelectedI = this.window.FirstLineI
		this.printWindow()
	}
}

func (this *Goat) Select(iKey uint16) {
	this.SelectKeyAndLine(iKey)
	this.window.FirstLineI = this.keys.GetSelected().LineI
}

func (this *Goat) SelectNext() {
	var i uint16
	if this.keys.SelectedI < this.keys.Len()-1 {
		i = this.keys.SelectedI + 1
	} else {
		i = 0
		this.window.FirstLineI = 0
	}
	this.SelectKeyAndLine(i)

	// adjust first line
	l1 := this.keys.GetSelected().LineI - this.window.FirstLineI
	windowHeight := this.WindowHeight()
	// trace.Printf("%d,  %d  (%d %d)", l1, l2, this.keys.GetSelected().LineI, this.window.FirstLineI)
	if l1 > windowHeight {
		// trace.Printf("out")
		this.window.FirstLineI = this.keys.GetSelected().LineI - windowHeight
	}
	if activeGoat == this {
		this.printWindow()
	}
}

// WindowHeight is not the number of lines but the height span (number of lines - 1)
func (this *Goat) WindowHeight() uint16 {
	return (sd.Rows.Player - 2) - (sd.Rows.Window + 1)
}

func (this *Goat) SelectPrev() {
	var i uint16
	if this.keys.SelectedI > 0 {
		i = this.keys.SelectedI - 1
	} else {
		i = this.keys.Len() - 1
		windowHeight := this.WindowHeight()
		linesN := this.window.Lines.Len()
		if linesN < windowHeight {
			this.window.FirstLineI = this.keys.Sl[i].LineI - linesN + 1
		} else {
			this.window.FirstLineI = this.keys.Sl[i].LineI - windowHeight
		}
	}
	this.SelectKeyAndLine(i)

	// adjust first line
	l1 := int(this.keys.GetSelected().LineI) - int(this.window.FirstLineI)
	// trace.Printf("%d  (%d %d)", l1, this.keys.GetSelected().LineI, this.window.FirstLineI)
	if l1 < 0 {
		// trace.Printf("out")
		this.window.FirstLineI = this.keys.GetSelected().LineI
	}
	if activeGoat == this {
		this.printWindow()
	}
}

func (this *Goat) SelectKeyAndLine(iKey uint16) {
	this.keys.Select(iKey)
	var iSelectedLine uint16
	if this.window.IsFolded {
		if key := this.keys.Get(iKey); key != nil {
			iSelectedLine = key.LineI
		}
	} else {
		iSelectedLine = iKey
	}
	this.window.Lines.Select(iSelectedLine)
}

func (this *Goat) showKeybindings() {
	if this == &keybindingsGoat.Goat {
		return
	}
	keybindingsGoat.preparex(this, nil, true)
	keybindingsGoat.setActiveAndPrint()
}

func (this *Goat) showPlayCommands() {
	if this == &keybindingsGoat.Goat {
		return
	}
	keybindingsGoat.preparex(this, &playCommands, true)
	keybindingsGoat.setActiveAndPrint()
}

func (this *Goat) addCommands() {
	this.cmms = append(this.cmms,
		typedef.TCommand{Key: K.F1, Desc: "Show key bindings", Func: this.showKeybindings},
		typedef.TCommand{Key: K.F2, Desc: "Open contextual menu", Func: this.outer.openContext},
		typedef.TCommand{Key: K.F4, Desc: "Show player commands", Func: this.showPlayCommands})
}

func (this *Goat) saveConfig(that any, indent bool) {
	trace.Println(this.t, "save config")
	json.WriteJSON(this.makeJsonFilename(), that, indent)
}

func (this *Goat) makeJsonFilename() string {
	return fmt.Sprintf("%s%s.json", K.DIR_CONFIG, utils.Dash(this.name))
}

func (this *Goat) loadConfig(that any) {
	trace.Println(this.t, "load config")
	json.ReadJSON(this.makeJsonFilename(), that)
}
