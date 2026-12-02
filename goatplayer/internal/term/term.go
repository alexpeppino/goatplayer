package term

import "goatplayer/internal/term/ctlseqs"

var (
	IsTimingPaused bool
)

func EndNormalScreen() {
	ctlseqs.AltScreenOn()
	ctlseqs.SetCursorInvisible()
	IsTimingPaused = false
}

func StartNormalScreen() {
	ctlseqs.AltScreenOff()
	// ctlseqs.ClearScreen()
	IsTimingPaused = true
	ctlseqs.SetCursorNormal()
}
