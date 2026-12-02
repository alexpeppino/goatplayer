package linereader

import "goatplayer/internal/commandline"

type GBehText struct {
	GBehavior
}

// KeyEnter returns true because the caller must return.

func (this *GBehText) onKeyEnter() bool {
	commandline.Line.Text = item.Text
	return false
}

func (this *GBehText) onArrowUp() bool   { return false }
func (this *GBehText) onArrowDown() bool { return false }
func (this *GBehText) onCharSpace() bool { return false }
func (this *GBehText) onNewChar() bool   { return false }
