package linereader

import (
	"fmt"
	"goatplayer/internal/echo"
	"goatplayer/internal/trace"
)

type eEditStatus uint16

const (
	onArgNameStart eEditStatus = iota
	onArgNameEditing
	onArgValueStart
	onArgValueEditing
	onArgAnotherValueStart
	onArgRightLimitValueStart
)

type SelectionGoatIn interface {
	ArgName()
	SelectNext()
	SelectPrev()
	NextPage()
	PrevPage()
	// Enter returns the string for the selected key.
	Enter() (string, string)
	NewPattern(string)
	PrepareWithStrings([]string)
	NewListWithStrings([]string, string)
	// NewListWithAudiofiles starts a list with audiofiles.
	NewListWithAudiofiles()
	IsListWithAudiofiles() bool
	IsListWithStrings() bool
	ResetListmode()
}

func traceText() {
	trace.Printf("text: '%s'", item.Text)
	trace.Printf("       0123456789·123456789·123456789·123456789·123456789·123456789·123456789")
}

func traceCfg() {
	traceText()
	trace.Printf("cursor pos %v, text len %v, left limit %v, arg name '%v', inside quotes %v, call selection %v",
		cfg_cursorPos,
		cfg_textLen,
		item.LeftLimit,
		Cfg_ArgName,
		cfg_inside_quotes,
		cfg_callSelection)
}

func printEditStatus() {
	var s string
	switch editStatus {
	case onArgNameStart:
		s = "onArgNameStart"
	case onArgValueStart:
		s = "onArgValueStart " + Cfg_ArgName
	case onArgAnotherValueStart:
		s = "onArgAnotherValueStart " + Cfg_ArgName
	case onArgRightLimitValueStart:
		s = "onArgRightLimitValueStart " + Cfg_ArgName
	}
	echo.AddStringWithPos(0, 0, fmt.Sprintf("%s (%d, %d)  ", s, cfg_cursorPos, item.LeftLimit))
	echo.FlushRestoringCursor()
}
