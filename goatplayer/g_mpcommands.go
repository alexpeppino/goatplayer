package main

import (
	"goatplayer/internal/K"
	"goatplayer/internal/mpcommands"
	"goatplayer/internal/settinger"
	sd "goatplayer/internal/shareddata"
	"goatplayer/internal/small/typedef"
	"goatplayer/internal/stylist"
	"goatplayer/internal/table"
	"goatplayer/internal/trace"
	"goatplayer/internal/view"
	"os"
)

type GMpCommands struct {
	Goat
	MpCommands []mpcommands.TCommand
}

func newMpCommandsGoat(name string) *GMpCommands {
	this := &GMpCommands{}
	this.Goat.outer = this
	this.Goat.ini(name)
	this.addCommands()
	return this
}

func (this *GMpCommands) LoadConfig() string {
	filename := this.makeJsonFilename()
	var answer string
	if _, err := os.Stat(filename); err == nil {
		trace.Println(this.t, "load config, file exists")
		answer = "Mp commands: config file exists; load config file."
		this.loadConfig(&this.MpCommands)
		this.prepareMpCommandSettings()
	} else {
		trace.Println(this.t, "load config, file does not exist")
		answer = "Mp commands: config file does not exist; use default values and save config file."
		this.MpCommands = mpcommands.GetDefaultCommands()
		mpcommandsGoat.prepareMpCommandSettings()
		this.saveConfig(this.MpCommands, true)
	}
	return answer
}

func (this *GMpCommands) SaveConfig() {

}

func (this *GMpCommands) prepareMpCommandSettings() {
	var item settinger.TItem
	item.SetValues([]string{settinger.ON, settinger.OFF}, 1)
	for i := range len(this.MpCommands) {
		command := &this.MpCommands[i]
		command.SetItem(item)
	}
}

// func (this *GMpCommands) save() {
// 	for i := range len(this.Commands) {
// 		command := &this.Commands[i]
// 		command.Status = command.GetItem().GetValueS()
// 	}
// }

func (this *GMpCommands) terminate() {
	trace.Println(this.t, "terminate")
	// this.saveConfig(this.MpCommands, true)
}

// func (this *GMpCommands) execCommand() {
// 	trace.Println(this.t, "exec command")

// }

func (this *GMpCommands) close() {
	playerGoat.setActiveAndPrint()
}

func (this *GMpCommands) minus() {
	trace.Println(this.t, "minus")
	command := this.keys.GetSelected().Any.(*mpcommands.TCommand)
	if command.GetItem().Minus() {
		command.Exec()
	}
	this.prepare(true)
	this.printWindow()
}

func (this *GMpCommands) plus() {
	trace.Println(this.t, "plus")
	command := this.keys.GetSelected().Any.(*mpcommands.TCommand)
	if command.GetItem().Plus() {
		command.Exec()
	}
	this.prepare(true)
	this.printWindow()
}

func (this *GMpCommands) prepare(reset bool) {
	var iLine uint16

	this.keys.Sl = nil
	this.window.Lines.Sl = nil
	if reset {
		this.keys.ActiveI = K.UNSET
	}
	this.header = view.MakeHeader(this.capitalizedName)

	addLine := func(command *mpcommands.TCommand) {
		item := command.GetItem()
		var segments []stylist.TSegment
		name := command.Name
		value := item.GetValueS()
		segments = append(segments,
			stylist.TSegment{Text: " " + name, Style: stylist.Normal, Width: sd.TermSize.ColsN - 18},
			stylist.TSegment{Text: value + " ", Style: stylist.NormalBoldRight, Width: 16})
		textNormal := stylist.EchoSliceColumns(&segments, true)
		segments = nil
		segments = append(segments,
			stylist.TSegment{Text: " " + name, Style: stylist.NormalSel, Width: sd.TermSize.ColsN - 18},
			stylist.TSegment{Text: value + " ", Style: stylist.NormalBoldSelRight, Width: 16})
		textSelected := stylist.EchoSliceColumns(&segments, true)

		this.keys.Append(&table.TKey{Value: name, LineI: iLine, Any: command}) //! Any is a pointer to command
		this.window.Lines.Append(&table.TLine{
			Text:           name,
			Normal:         textNormal,
			Selected:       textSelected,
			SelectedActive: name,
			KeyI:           iLine})
		iLine++
	}

	for i := range len(this.MpCommands) {
		addLine(&this.MpCommands[i])
	}
}

func (this *GMpCommands) execCommandLine() { this.printWindow() }

func (this *GMpCommands) addCommands() {
	this.cmms = append(this.cmms,
		typedef.TCommand{Key: K.ESC, Desc: "Close", Func: this.close},
		typedef.TCommand{Key: K.ARROW_UP, Desc: "Select previous", Func: this.SelectPrev},
		typedef.TCommand{Key: K.ARROW_DOWN, Desc: "Select next", Func: this.SelectNext},
		typedef.TCommand{Key: K.ARROW_LEFT, Desc: "Previous value", Func: this.minus},
		typedef.TCommand{Key: K.ARROW_RIGHT, Desc: "Next value", Func: this.plus},
	)

	// this.window.ContextCmms = append(this.window.ContextCmms,
	// 	typedef.TCommand{Key: "v", Desc: "View this list", Func: this.viewThisList},
	// 	typedef.TCommand{Key: "p", Desc: "Play this list", Func: this.playThisList})
}
