package linereader

import (
	"fmt"
	"goatplayer/internal/K/args"
	"goatplayer/internal/commandline"
	"goatplayer/internal/small/utils"
	"goatplayer/internal/trace"
	"slices"
	"strings"
)

type GSetBeh struct {
	GBehavior
}

// onKeyEnter returns true because the caller must return.
// for this beh, is simple, arguments with or without values
func (this *GSetBeh) onKeyEnter() bool {
	var leftLimit uint16
	if cfg_callSelection {
		trace.Printf("set beh, on key enter, call selection")
		traceCfg()
		keyFromSelection, _ := SelectionGoat.Enter()
		// replace pattern with key taken from selection list
		i := strings.LastIndex(item.Text, " ")
		item.Text = item.Text[:i+1]
		if slices.Contains(args.OnlySetArgs[args.SET], keyFromSelection) {
			// args without arguments (only set)
			item.Text += fmt.Sprintf("%s", keyFromSelection)
		} else {
			// args with values
			item.Text += fmt.Sprintf("%s=", keyFromSelection)
			leftLimit = utils.RuneLen(&item.Text)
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
		commandline.Line.ParseAll(item.Text)
	}
	return false
}

func (this *GSetBeh) onCharSpace() bool {
	if cfg_inside_quotes {
		trace.Printf("tagset, on char space, is inside quotes")
		return true
	} else {
		trace.Printf("tagset, on char space, new selection list")
		SelectionGoat.NewListWithStrings(args.Arguments[args.TAGSET], "tagset arguments")
		cfg_callSelection = true
		item.LeftLimit = utils.RuneLen(&item.Text)
		return true
	}
}

func (this *GSetBeh) onArrowUp() bool {
	if cfg_callSelection {
		SelectionGoat.SelectPrev()
		return true
	}
	return false
}

func (this *GSetBeh) onArrowDown() bool {
	if cfg_callSelection {
		SelectionGoat.SelectNext()
		return true
	}
	return false
}

func (this *GSetBeh) onNewChar() bool {
	trace.Printf("tagset, on new char")
	if cfg_callSelection {
		SelectionGoat.NewPattern(item.Text[item.LeftLimit : cfg_cursorPos+1])
	}
	traceCfg()
	return true
}
