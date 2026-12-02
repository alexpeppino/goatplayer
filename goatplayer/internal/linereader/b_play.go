package linereader

import (
	"fmt"
	"goatplayer/internal/K"
	"goatplayer/internal/K/args"
	cl "goatplayer/internal/commandline"
	"goatplayer/internal/small/utils"
	"goatplayer/internal/trace"
	"slices"
	"strings"
)

type GPlayBeh struct {
	GBehavior
}

func (this *GPlayBeh) onArrowUp() bool {
	if cfg_callSelection {
		SelectionGoat.SelectPrev()
		return true
	}
	return false
}

func (this *GPlayBeh) onArrowDown() bool {
	if cfg_callSelection {
		SelectionGoat.SelectNext()
		return true
	}
	return false
}

func (this *GPlayBeh) onCharEqual() bool {
	Cfg_ArgName = item.Text[item.ArgStartPos:cfg_textLen]
	if slices.Contains(args.FieldNamesPlus, Cfg_ArgName) {
		SelectionGoat.NewListWithAudiofiles()
		editStatus = onArgValueStart
		// SelectionGoat.ArgName()
		cfg_callSelection = true
	}
	item.LeftLimit = cfg_cursorPos + 1
	return true
}

func (this *GPlayBeh) onKeyEsc() bool {
	trace.Printf("kind is play, esc")
	if cfg_cursorPos != 0 {
		if cfg_cursorPos == item.ArgStartPos {
			resetText()
		} else {
			resetLastArg()
		}
		if doPrintEditStatus {
			printEditStatus()
		}
		printCommandLine()
	}
	return true
}

func (this *GPlayBeh) onKeyEnter() bool {
	trace.Printf("kind1, on key enter")
	traceCfg()

	if cfg_callSelection {
		trace.Printf("it is a call selection")
		keyFromSelection, fieldName := SelectionGoat.Enter()
		trace.Printf("got key and field name from selection list: '%s', '%s'", keyFromSelection, fieldName)
		if SelectionGoat.IsListWithAudiofiles() {
			cfg_inside_quotes = false
			// enter has been pressed for selection from audiofiles
			trace.Printf("- enter for audiofiles")
			if keyFromSelection != "" {
				if fieldName != "" {
					// a field name has been returned too (any has multiple types of lines)
					i := strings.LastIndex(item.Text, " ")
					item.Text = item.Text[:i+1] // ❬
					item.Text += fmt.Sprintf("%s=%s%s%s", fieldName, K.CHAR_OPEN_PRECISE, keyFromSelection, K.CHAR_CLOSE_PRECISE)
					printCommandLine()
					cfg_callSelection = false
				} else {
					// add the precise value taken from the selection list
					var i int
					if i = strings.LastIndex(item.Text, ","); i == -1 {
						i = strings.LastIndex(item.Text, "=")
					}
					item.Text = item.Text[:i+1]
					item.Text += fmt.Sprintf("%s%s%s", K.CHAR_OPEN_PRECISE, keyFromSelection, K.CHAR_CLOSE_PRECISE)
					printCommandLine()
					cfg_callSelection = false
				}
			} else {
				cfg_callSelection = false
			}
			SelectionGoat.ResetListmode()

		} else if SelectionGoat.IsListWithStrings() {
			// enter has been pressed for slice selection
			trace.Printf("  enter for slice")

			trace.Printf("- remove the pattern, add the selected key as the arg name")
			// remove the pattern
			i := strings.LastIndex(item.Text, " ")
			item.Text = item.Text[:i+1]
			// add the selected key as the arg name
			if slices.Contains(args.OnlySet, keyFromSelection) {
				item.Text += keyFromSelection
			} else {
				item.Text += fmt.Sprintf("%s=", keyFromSelection)
			}
			Cfg_ArgName = keyFromSelection

			if slices.Contains(args.FieldNamesPlus, Cfg_ArgName) {
				// now, start a new selection for the selected field
				trace.Printf("- enter is for slice, arg name is '%s', select audiofiles", Cfg_ArgName)
				item.LeftLimit = utils.RuneLen(&item.Text)
				SelectionGoat.NewListWithAudiofiles()
				SelectionGoat.NewPattern("")
			} else {
				trace.Printf("lr, enter, strings, not a field")
				cfg_callSelection = false
				SelectionGoat.ResetListmode()
			}
		} else {
			item.Text = strings.TrimSuffix(item.Text, "=")
		}
		printCommandLine()
		moveCursorToEnd()
		traceCfg()
		return true
	} else { // !cfg_callSelection
		// parse the last arg??
		if cfg_inside_quotes {
			// close the quotes
			item.Text += K.DOUBLE_QUOTE
		}
		cl.Line.ParseAll(item.Text)
		cl.FilterByLastArg()
		traceCfg()
		return false
	}
}

func (this *GPlayBeh) onCharComma() bool {
	trace.Printf("kind is play, on char comma")
	traceCfg()
	editStatus = onArgAnotherValueStart
	moveCursorToEnd()
	item.LeftLimit = cfg_cursorPos
	if true { //slices.Contains(args.FieldNames, Cfg_ArgName) {
		SelectionGoat.NewListWithAudiofiles()
		SelectionGoat.NewPattern("")
		editStatus = onArgValueStart
		// SelectionGoat.ArgName()
		cfg_callSelection = true
	}
	traceCfg()
	return true
}

func (this *GPlayBeh) onCharColon() bool {
	editStatus = onArgRightLimitValueStart
	item.LeftLimit = cfg_cursorPos + 1
	return true
}

func (this *GPlayBeh) onCharSpace() bool {
	trace.Println("kind is play, on char space, inside quote is", cfg_inside_quotes)
	// new arg
	// parseAndTraceCommandLine()
	if cfg_inside_quotes {
		return this.onNewChar()
	} else {
		if strings.HasSuffix(item.Text, "= ") {
			item.Text, _ = strings.CutSuffix(item.Text, "= ")
			item.Text += " "
		}

		cl.Line.ParseAll(item.Text)
		cl.FilterByLastArg()
		allPlayArguments := args.Arguments[args.PLAY]
		slices.Sort(allPlayArguments)
		SelectionGoat.NewListWithStrings(allPlayArguments, "select argument")
		cfg_callSelection = true
		editStatus = onArgNameStart
		moveCursorToEnd()
		item.ArgStartPos = cfg_cursorPos
		item.LeftLimit = cfg_cursorPos
	}
	return true
}

// onNewChar: if inside quotes, add 1 to left limit.
func (this *GPlayBeh) onNewChar() bool {
	trace.Printf("play beh, on new char")
	traceCfg()
	if cfg_callSelection {
		var leftLimit uint16 = item.LeftLimit
		if cfg_inside_quotes {
			leftLimit++
		}
		SelectionGoat.NewPattern(string([]rune(item.Text)[leftLimit : cfg_cursorPos+1]))
	}
	return true
}
