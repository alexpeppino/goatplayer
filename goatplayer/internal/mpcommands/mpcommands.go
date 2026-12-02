package mpcommands

import (
	"goatplayer/internal/mediaplayer"
	"goatplayer/internal/settinger"
	"goatplayer/internal/trace"
)

type TCommand struct {
	Name   string
	On     string
	Off    string
	Status string
	item   settinger.TItem
}

func (this *TCommand) SetItem(item settinger.TItem) {
	this.item = item
}

func (this *TCommand) GetItem() *settinger.TItem {
	return &this.item
}

func (this *TCommand) Exec() {
	value := this.item.GetValueS()
	trace.Println("tcommand, exec, value is: ", value)
	switch value {
	case settinger.ON:
		trace.Println("- on is:", this.On)
		mediaplayer.ExecCommand(this.On)
	case settinger.OFF:
		trace.Println("- off is:", this.Off)
		mediaplayer.ExecCommand(this.Off)
	}
}

const (
	AF_ADD    = "af add"
	AF_REMOVE = "af remove"
)

func GetDefaultCommands() []TCommand {
	trace.Println("reset values")
	var mpcommands []TCommand
	mpcommands = append(mpcommands,
		TCommand{
			Name:   "Surround",
			Status: settinger.OFF,
			On:     AF_ADD + " surround",
			Off:    AF_REMOVE + " surround"},
		TCommand{
			Name:   "Vibrato audio filter",
			Status: settinger.OFF,
			On:     AF_ADD + " vibrato",
			Off:    AF_REMOVE + " vibrato"},
		TCommand{
			Name:   "Audio pitch correction",
			Status: settinger.OFF,
			On:     "set audio-pitch-correction yes",
			Off:    "set audio-pitch-correction no"},
		TCommand{
			Name:   "Haas audio filter",
			Status: settinger.OFF,
			On:     AF_ADD + " haas",
			Off:    AF_REMOVE + " haas"},
		TCommand{
			Name:   "Speech norm audio filter",
			Status: settinger.OFF,
			On:     AF_ADD + " speechnorm",
			Off:    AF_REMOVE + " speechnorm"},
		TCommand{
			Name:   "Aphaser audio filter",
			Status: settinger.OFF,
			On:     AF_ADD + " aphaser",
			Off:    AF_REMOVE + " aphaser"},
		TCommand{
			Name:   "Tremolo audio filter",
			Status: settinger.OFF,
			On:     AF_ADD + " tremolo",
			Off:    AF_REMOVE + " tremolo"})
	return mpcommands
}
