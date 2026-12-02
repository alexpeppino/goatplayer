// Call [ReadLine] or [ReadKey].
package linereader

import (
	"context"
	"fmt"
	"goatplayer/internal/K"
	"goatplayer/internal/K/args"
	cl "goatplayer/internal/commandline"
	"goatplayer/internal/linereader/history"
	sd "goatplayer/internal/shareddata"
	"goatplayer/internal/small/utils"
	"goatplayer/internal/stylist"
	"goatplayer/internal/term/ctlseqs"
	"goatplayer/internal/term/stty"
	"goatplayer/internal/trace"
	"log"
	"os"
	"strings"

	"golang.design/x/clipboard"
)

type TConfig struct {
}

// cfgK1
var (
	cfg_cursorPos     uint16
	cfg_textLen       uint16
	cfg_callSelection bool
	cfg_inside_quotes bool
	Cfg_ArgName       string
)

var (
	Key       string
	inputChar string
	firstByte string // the first byte of inputChar
	buf       []byte
	// segment           string
	editStatus eEditStatus
	// argValueStartPos  uint16
	// argValue          string
	item              history.TItem // the present history item
	doPrintEditStatus bool
	SelectionGoat     SelectionGoatIn
	prompt            string
	iRow              uint16
	isFirstArg        bool
)

func PressEnterToContinue() {
	ReadLine(&Behaviors.Text, "Press Enter to continue.", "")
	fmt.Println()
}

func ReadKey() {
	stty.CBreakMin1()
	var by []byte
	by = make([]byte, 20)
	le, _ := os.Stdin.Read(by)
	Key = string(by[0:le])
}

// moveCursorToEnd sets the cursor after the Text.
func moveCursorToEnd() {
	cfg_cursorPos = utils.RuneLen(&item.Text)
}

// resetLastArg erases the last argument and goes back to the previous if there is one.
func resetLastArg() {
	item.Text = item.Text[:item.ArgStartPos]
	cfg_cursorPos = item.ArgStartPos
	item.LeftLimit = item.ArgStartPos
	editStatus = onArgNameStart
}

func resetText() {
	item.Text = ""
	item.LeftLimit = 0
	item.ArgStartPos = 0
	editStatus = onArgNameStart
}

// ReadLine reads an input line. Default behavior is Command.
//
// When entering a value, always check if it's inside quotes; if it is, add 1 to the left index of the segment before calling the selection list new pattern method; and when a space is typed, call the on new char method.
//
// After loading a new item from the history, reset the line parameters.
func ReadLine(behavior IBehavior, thePrompt string, initialValue string) {
	// Config prompt
	if thePrompt != "" {
		prompt = thePrompt + " "
	} else {
		prompt = "$ "
	}
	// Config behavior
	if behavior == nil {
		activeBeh = &Behaviors.Command
	} else {
		activeBeh = behavior
	}
	// Set term row index
	if behavior != &Behaviors.Text {
		iRow = sd.Rows.CommandLine
	} else {
		iRow, _ = ctlseqs.GetCursorPosition()
	}
	//
	buf = make([]byte, 20)

	stty.EchoOff()
	stty.CBreakMin1()

	// Initial value of the text
	item.Text = initialValue
	cfg_cursorPos = uint16(len(initialValue))
	printCommandLine()
	setCursorPos()
	ctlseqs.SetCursorNormal()

	isFirstArg = true
	history.Append(item)
	cl.Line.Start()
	item.LeftLimit = 0
	item.ArgStartPos = 0
	editStatus = onArgNameStart

	for {
		le, _ := os.Stdin.Read(buf)
		inputChar = string(buf[0:le])
		firstByte = string(buf[:1])
		cfg_textLen = utils.RuneLen(&item.Text)
		trace.Printf("----- lr, input char is '%v', behavior is %s", GetKeyName(inputChar), activeBeh.getName())

		switch firstByte {
		case K.ESC:
			// first byte is ESC (escape sequence)
			switch inputChar {
			case K.F8, K.ALT_K:
				trace.Printf("lr, input is F8")
				cl.Line.Command = K.F8
				return
			case K.ESC:
				if !activeBeh.onKeyEsc() {
					trace.Printf("read command line, char is esc, reset")
					item.Text = ""
					printCommandLine()
				}
			case K.ALT_V:
				pasteFromClipboard()
			case K.DELETE:
				onKeyDelete()
			case K.HOME:
				cfg_cursorPos = item.LeftLimit
			case K.END:
				cfg_cursorPos = cfg_textLen
			case K.ARROW_LEFT, K.ALT_U:
				if cfg_cursorPos > item.LeftLimit {
					cfg_cursorPos--
				}
			case K.ARROW_RIGHT, K.ALT_P:
				if cfg_cursorPos < cfg_textLen {
					cfg_cursorPos++
				}
			case K.ARROW_UP, K.ALT_O:
				if !activeBeh.onArrowUp() {
					item = history.GetPrev()
					editStatus = onArgValueStart
					cfg_inside_quotes = false
					cfg_callSelection = false
					printCommandLine()
					moveCursorToEnd()
					activeBeh = &Behaviors.Play
				}
			case K.ARROW_DOWN, K.ALT_I:
				if !activeBeh.onArrowDown() {
					item = history.GetNext()
					editStatus = onArgValueStart
					cfg_inside_quotes = false
					cfg_callSelection = false
					printCommandLine()
					moveCursorToEnd()
					activeBeh = &Behaviors.Play
				}
			case K.PAGE_DOWN:
				if cfg_callSelection {
					SelectionGoat.NextPage()
				}
			case K.PAGE_UP:
				if cfg_callSelection {
					SelectionGoat.PrevPage()
				}
			}
		case K.ENTER:
			// first byte is ENTER
			// if strings.HasPrefix(item.Text, args.HISTORY) {
			// 	cl.Line.Command = args.HISTORY
			// 	history.DeleteLastItem()
			// 	return
			// }
			if !activeBeh.onKeyEnter() {
				trace.Printf("lr, read command line, enter")
				if activeBeh == &Behaviors.Command {
					// Enter pressed when still in beh command. The client receives the command only.
					cl.Line.Command = strings.TrimSpace(item.Text)
					trace.Printf("lr, enter key pressed when behavior is command, command is '%s'", cl.Line.Command)
					history.DeleteLastItem()
					ctlseqs.SetCursorInvisible()
					return
				}
				if strings.HasPrefix(item.Text, args.PLAY) || strings.HasPrefix(item.Text, args.VIEW) {
					//! move this code in the play beh
					// cl.Line.ColorizeText()
					// item.ColoredText = cl.Line.ColoredText
					history.SetLastItem(item)
					history.Cfg.SaveConfig()
				} else {
					history.DeleteLastItem()
				}
				trace.Printf("lr, returning")
				ctlseqs.SetCursorInvisible()
				return
			}
		default: // first byte
			switch inputChar {
			case K.BACKSPACE:
				onKeyBackspace()
			default:
				// adding new char
				if cfg_cursorPos == cfg_textLen {
					// adding at the end (cursor is at the end, after the last char)
					item.Text += inputChar
					switch inputChar {
					case K.DOUBLE_QUOTE:
						cfg_inside_quotes = !cfg_inside_quotes
						traceCfg()
						// open or close quotes
					case "=":
						activeBeh.onCharEqual()
					case ",":
						trace.Printf("read line, char is comma")
						activeBeh.onCharComma()
					case ":":
						activeBeh.onCharColon()
					case "$":
						onSmartAliases()
					case "-":
						onSmartAliases()
					case K.SPACE:
						if isFirstArg {
							trace.Printf("on char space, is first arg (command)")
							SetBehavior()
							isFirstArg = false
							traceCfg()
						} else {
							activeBeh.onCharSpace()
						}
					default:
						activeBeh.onNewChar()
					}
					cfg_cursorPos = utils.RuneLen(&item.Text)
				} else {
					// cursor is in the middle
					ru := []rune(item.Text)
					le := len(ru)
					item.Text = string(ru[:cfg_cursorPos])
					item.Text += inputChar
					item.Text += string(ru[cfg_cursorPos:le])
					cfg_cursorPos++
				}
			} // switch inputChar
			printCommandLine()
		} // switch firstByte
		setCursorPos()
		if doPrintEditStatus {
			printEditStatus()
		}
		if history.IsLast() {
			trace.Printf("lr, read line, history, is the last item")
			history.UpdateCurrentItem(item)
		}
	}
}

func replaceWithLongCommand() {
	trimmed := strings.TrimSpace(item.Text)
	long, ok := cl.MpShortCommand[trimmed]
	if ok {
		item.Text = long + " "
	}
}

func SetBehavior() {
	trace.Printf("lr, set behavior")
	if activeBeh == &Behaviors.Text {
		return
	}
	// What is the command?
	replaceWithLongCommand()
	trace.Printf("text '%s'", item.Text)
	cl.ParseOnlyCommand(item.Text)
	trace.Printf("set behavior, command is '%s'", cl.Line.Command)
	switch cl.Line.Command {
	case args.PLAY, args.VIEW, args.ADD:
		trace.Printf("behavior is play")
		activeBeh = &Behaviors.Play
		SelectionGoat.NewListWithStrings(args.Arguments[args.PLAY], "select argument")
		SelectionGoat.NewPattern("")
		cfg_callSelection = true
	case args.TAGSET:
		trace.Printf("behavior is tagset")
		activeBeh = &Behaviors.Tagset
		SelectionGoat.NewListWithStrings(args.Arguments[args.TAGSET], "select argument")
		SelectionGoat.NewPattern("")
		cfg_callSelection = true
	case args.SET:
		trace.Printf("behavior is set")
		activeBeh = &Behaviors.Set
		SelectionGoat.NewListWithStrings(args.Arguments[args.SET], "select argument")
		SelectionGoat.NewPattern("")
		cfg_callSelection = true
	}
	moveCursorToEnd()
	item.LeftLimit = cfg_cursorPos
}

// parseAndTraceCommandLine
// func parseAndTraceCommandLine() {
// 	cl.ParseArguments(item.Text)
// 	cl.ParseValues(cl.RawArgs)
// 	name, value := cl.GetLastArg()
// 	trace.Print("last arg name/value is '%s'/'%s'", name, value)
// }

func pasteFromClipboard() {
	if err := clipboard.Init(); err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	b, err := clipboard.Read(ctx, clipboard.FmtText)
	if err != nil {
		log.Fatal(err)
	}
	item.Text += string(b)
	cfg_cursorPos = uint16(len(item.Text))
	printCommandLine()
}

func onKeyDelete() {
	// fmt.Printf("\ndelete %q %#v\n", inputChar, inputChar)
	if len(item.Text) > 0 && cfg_cursorPos < cfg_textLen {
		ru := []rune(item.Text)
		le := len(ru)
		item.Text = string(ru[:cfg_cursorPos])
		item.Text += string(ru[cfg_cursorPos+1 : le])
		printCommandLine()
	}
}

func onKeyBackspace() {
	// input is backspace
	if len(item.Text) > 0 && cfg_cursorPos > item.LeftLimit {
		ru := []rune(item.Text)
		le := len(ru)
		item.Text = string(ru[:cfg_cursorPos-1])
		item.Text += string(ru[cfg_cursorPos:le])
		cfg_cursorPos--
	}
}

func printCommandLine() {
	s := item.Text
	s = stylist.Normal.EchoWidth(sd.TermSize.ColsN-uint16(len(prompt)), s)
	// utils.AdjustWidth(&s, sd.TermSize.ColsN-2)
	fmt.Print("\r", prompt, s)
}

// setCursorPos; when kind is play, places the cursor at the bottom line, at cursor pos + prompt len.
func setCursorPos() {
	ctlseqs.SetCursorPos(iRow, cfg_cursorPos+uint16(len(prompt)))
}

func onSmartAliases() {
	switch item.Text {
	case "$":
		trace.Printf("smart alias, list commands")
		item.Text = ""
		moveCursorToEnd()
		cfg_callSelection = true
		SelectionGoat.NewListWithStrings(args.Commands, "select command")
		SelectionGoat.NewPattern("")
	case "-":
		isFirstArg = false
		item.Text = "play any="
		editStatus = onArgValueStart
		moveCursorToEnd()
		item.LeftLimit = cfg_cursorPos
		Cfg_ArgName = args.ANY
		cfg_callSelection = true
		activeBeh = &Behaviors.Play
		trace.Printf("smart alias, kind is play")
		traceCfg()
		SelectionGoat.NewListWithAudiofiles()
		SelectionGoat.NewPattern("")
	}
}
