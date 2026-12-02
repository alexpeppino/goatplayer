package linereader

import (
	"fmt"
	"goatplayer/internal/K"
	"goatplayer/internal/K/args"
	af "goatplayer/internal/audiofiles"
	cl "goatplayer/internal/commandline"
	sd "goatplayer/internal/shareddata"
	"goatplayer/internal/small/utils"
	"goatplayer/internal/trace"
	"slices"
	"strings"
)

type GTagsetBeh struct {
	GBehavior
}

// KeyEnter returns true because the caller must return.
func (this *GTagsetBeh) onKeyEnter() bool {
	var leftLimit uint16
	if cfg_callSelection {
		trace.Printf("tagset, on key enter, call selection")
		traceCfg()
		keyFromSelection, _ := SelectionGoat.Enter()
		// replace pattern with key taken from selection list
		i := strings.LastIndex(item.Text, " ")
		item.Text = item.Text[:i+1]
		if slices.Contains(args.OnlySetArgs[args.TAGSET], keyFromSelection) {
			item.Text += fmt.Sprintf("%s", keyFromSelection)
		} else {
			item.Text += fmt.Sprintf("%s=", keyFromSelection)
			leftLimit = utils.RuneLen(&item.Text)
			// If tag field is title or album, takes the value from the player and appends it into the editor.
			switch keyFromSelection {
			case args.TITLE:
				item.Text += K.DOUBLE_QUOTE + af.GetAudiof(sd.PlayerKeys.GetSelected().DbIndex).Title + K.DOUBLE_QUOTE
			case args.ALBUM:
				item.Text += K.DOUBLE_QUOTE + af.GetAudiof(sd.PlayerKeys.GetSelected().DbIndex).Album + K.DOUBLE_QUOTE
			}
		}
		//
		moveCursorToEnd()
		item.LeftLimit = leftLimit
		printCommandLine()
		setCursorPos()
		cfg_callSelection = false
		traceCfg()
		return true
	} else {
		// editing is finished, parse the line and return to main loop
		cl.Line.ParseAll(item.Text)
	}
	return false
}

func (this *GTagsetBeh) onCharSpace() bool {
	if cfg_inside_quotes {
		trace.Printf("tagset, on char space, is inside quotes")
		return this.onNewChar()
	} else {
		trace.Printf("tagset, on char space, new selection list")
		SelectionGoat.NewListWithStrings(args.Arguments[args.TAGSET], "tagset arguments")
		cfg_callSelection = true
		item.LeftLimit = utils.RuneLen(&item.Text)
		return true
	}
}

func (this *GTagsetBeh) onArrowUp() bool {
	if cfg_callSelection {
		SelectionGoat.SelectPrev()
		return true
	}
	return false
}

func (this *GTagsetBeh) onArrowDown() bool {
	if cfg_callSelection {
		SelectionGoat.SelectNext()
		return true
	}
	return false
}

func (this *GTagsetBeh) onNewChar() bool {
	trace.Printf("tagset, on new char")
	if cfg_callSelection {
		var leftLimit = item.LeftLimit
		if cfg_inside_quotes {
			leftLimit++
		}
		SelectionGoat.NewPattern(item.Text[leftLimit : cfg_cursorPos+1])
	}
	traceCfg()
	return true
}
