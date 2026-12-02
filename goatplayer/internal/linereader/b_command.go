package linereader

import (
	"fmt"
	"goatplayer/internal/K/args"
	"goatplayer/internal/trace"
)

type GCommandBeh struct {
	GBehavior
}

// KeyEnter returns true because the caller must return.
func (this *GCommandBeh) onKeyEnter() bool {
	if cfg_callSelection {
		trace.Printf("beh is command, on key enter, call selection")
		traceCfg()
		keyFromSelection, _ := SelectionGoat.Enter()
		trace.Printf("key from selection is '%s'", keyFromSelection)
		// replace pattern with key taken from selection list
		item.Text = fmt.Sprintf("%s ", keyFromSelection)
		isFirstArg = false
		//
		moveCursorToEnd()
		item.LeftLimit = cfg_cursorPos
		printCommandLine()
		setCursorPos()
		cfg_callSelection = false
		traceCfg()
		switch keyFromSelection {
		case args.PLAY, args.VIEW:
			activeBeh = &Behaviors.Play
			activeBeh.onCharSpace()
		case args.TAGSET:
			activeBeh = &Behaviors.Tagset
			activeBeh.onCharSpace()
		default:
		}
		traceCfg()
		return true
	}
	traceCfg()
	return false
}

func (this *GCommandBeh) onKeyEsc() bool    { return false }
func (this *GCommandBeh) onCharEqual() bool { return false }
func (this *GCommandBeh) onCharComma() bool { return false }
func (this *GCommandBeh) onCharColon() bool { return false }

func (this *GCommandBeh) onCharSpace() bool {
	// trace.Print("kind is command, call new pattern")
	// SelectionGoat.NewPattern(item.Text)
	// return true
	return false
}

func (this *GCommandBeh) onArrowUp() bool {
	if cfg_callSelection {
		SelectionGoat.SelectPrev()
		return true
	}
	return false
}

func (this *GCommandBeh) onArrowDown() bool {
	if cfg_callSelection {
		SelectionGoat.SelectNext()
		return true
	}
	return false
}

func (this *GCommandBeh) onNewChar() bool {
	if cfg_callSelection {
		SelectionGoat.NewPattern(item.Text[item.LeftLimit : cfg_cursorPos+1])
	}
	return true
}
