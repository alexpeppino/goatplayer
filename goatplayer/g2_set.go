package main

import (
	a "goatplayer/internal/K/args"
	cl "goatplayer/internal/commandline"
	"goatplayer/internal/stylist"
	"goatplayer/internal/trace"
	"goatplayer/internal/view"
)

type GSet struct {
	Goat
}

func NewSetGoat(name string) *GSet {
	this := &GSet{}
	this.Goat.outer = this
	this.Goat.ini(name)
	return this
}

func (this *GSet) terminate()   {}
func (this *GSet) prepare(bool) {}

func (this *GSet) execCommandLine() {
	trace.Printf("set, exec command '%s'", cl.Line.Command)
	if len(cl.Line.Args) > 0 {
		firstArg := cl.Line.Args[0].Name
		trace.Printf("first arg is '%s'", firstArg)
		switch firstArg {
		case a.THEME:
			trace.Printf("theme...")
			stylist.Cfg.LoadConfig()
		case a.REDRAW:
			view.PrintHeaderAS(&cl.Line.Text)
			playerGoat.printWindow()
		default:
		}
	}
	activeGoat = &playerGoat.Goat
	playerGoat.printWindow()
	inputMode = KeyMode
}
