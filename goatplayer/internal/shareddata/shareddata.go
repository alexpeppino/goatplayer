package shareddata

import (
	"goatplayer/internal/table"
)

// var (
// 	RowsN uint16
// 	ColsN uint16
// )

type TTermSize struct {
	RowsN uint16
	ColsN uint16
}

var TermSize *TTermSize
var PlayerKeys *table.TKeys

type Func1 func() *string

var SharedFunc Func1

type IMyCiao interface {
	Ciao() string
}

type ISettings interface {
	SaveSettingsPart2()
}

var Settings ISettings

var MyCiao IMyCiao

var Rows = struct {
	Procedure   uint16
	Window      uint16
	Player      uint16
	Timing      uint16
	ProgressBar uint16
	CommandLine uint16
}{}
