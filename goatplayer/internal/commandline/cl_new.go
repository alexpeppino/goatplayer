package commandline

import (
	"fmt"
	"goatplayer/internal/K"
	"goatplayer/internal/K/args"
	a "goatplayer/internal/K/args"
	"goatplayer/internal/audiofiles"
	"goatplayer/internal/small/utils"
	"goatplayer/internal/stylist"
	"goatplayer/internal/trace"
	"slices"
	"strings"
)

var (
	Line TCommandLine
)

type TCommandLine struct {
	Command     string // the command line's first word
	Args        []GArg // all other args
	ActiveArg   *GArg
	Text        string // the original full command line
	ColoredText string
	DbIndexes   audiofiles.TDbIndexes
}

func (this *TCommandLine) Start() {
	this.Command = ""
	this.Args = nil
	this.Text = ""
	this.ActiveArg = nil
	this.DbIndexes.CopyFrom(&audiofiles.AllDbIndexes)
}

func (this *TCommandLine) AppendArg(name, value string) {
	this.Args = append(this.Args, GArg{Name: name, Value: value})
}

// GetArg to get an arg by its name.
func (this *TCommandLine) GetArg(name string) *GArg {
	for i := range this.Args {
		arg := &this.Args[i]
		if arg.Name == name {
			return &this.Args[i]
		}
	}
	return nil
}

// GetLastArg to get the last arg.
func (this *TCommandLine) GetLastArg() *GArg {
	if len(this.Args) == 0 {
		return nil
	}
	return &this.Args[len(this.Args)-1]
}

func (this *TCommandLine) GetArgBeforeLast() *GArg {
	le := len(this.Args)
	if le > 1 {
		return &this.Args[le-2]
	}
	return nil
}

// GArg may be a simple name/value arg of a field arg; the latter uses FieldValues too.
type GArg struct {
	Name        string
	Kind        TArgKind
	Value       string // for a field, contains the full string
	FieldValues *TFieldArgValues
}

type TFieldArgValues struct {
	PatternValues []string
	PreciseValues []string
	RangeValues   [][2]string
}

type TArgKind uint16

const (
	TagFieldArg TArgKind = iota
	NormalArg
)

type TColorizeOption uint16

const (
	History TColorizeOption = iota
	Header
)

// ColorizeText parses the line and composes the colored text.
// option:
// 0 -> use normal colors, make lines normal and selected;
// 1 -> use header colors
func (this *TCommandLine) ColorizeText(line string, width uint16, option TColorizeOption) (string, string) {
	var value string
	var notFirstValue bool
	var segments1 []stylist.TSegment
	var segments2 []stylist.TSegment

	this.ParseAll(line)

	if this.Command != a.PLAY && this.Command != a.VIEW {
		return "", ""
	}

	addNormal := func(value string) {
		if option == History {
			segments1 = append(segments1, stylist.TSegment{Text: value, Style: stylist.Normal})
			segments2 = append(segments2, stylist.TSegment{Text: value, Style: stylist.NormalSel})
		} else {
			segments1 = append(segments1, stylist.TSegment{Text: value, Style: stylist.Normal_Routine})
		}
	}

	addArgname := func(value string) {
		if option == History {
			segments1 = append(segments1, stylist.TSegment{Text: value, Style: stylist.ArgName})
			segments2 = append(segments2, stylist.TSegment{Text: value, Style: stylist.ArgNameSel})
		} else {
			segments1 = append(segments1, stylist.TSegment{Text: value, Style: stylist.ArgName_Routine})
		}
	}

	addColored := func(value string) {
		if option == History {
			segments1 = append(segments1, stylist.TSegment{Text: value, Style: stylist.Playing})
			segments2 = append(segments2, stylist.TSegment{Text: value, Style: stylist.PlayingSel})
		} else {
			segments1 = append(segments1, stylist.TSegment{Text: value, Style: stylist.Playing_Routine})
		}
	}

	if option == History {
		addNormal(" " + this.Command)
	} else {
	}

	for i := range len(this.Args) {
		notFirstValue = false
		arg := &this.Args[i]
		addArgname(" " + arg.Name)
		if arg.FieldValues != nil {
			addNormal("=")
			for _, value = range arg.FieldValues.PatternValues {
				if notFirstValue {
					addNormal(",")
				}
				if strings.Contains(value, " ") {
					addNormal(K.DOUBLE_QUOTE)
					addColored(value)
					addNormal(K.DOUBLE_QUOTE)
				} else {
					addColored(value)
				}
				notFirstValue = true
			}
			for _, value = range arg.FieldValues.PreciseValues {
				if notFirstValue {
					addNormal(",")
				}
				addNormal(K.CHAR_OPEN_PRECISE)
				addColored(value)
				addNormal(K.CHAR_CLOSE_PRECISE)
				notFirstValue = true
			}
			for _, value2 := range arg.FieldValues.RangeValues {
				if notFirstValue {
					addNormal(",")
				}
				addColored(value2[0] + ":" + value2[1])
				notFirstValue = true
			}
		} else {
			if arg.Value != TEXT_TRUE {
				addNormal("=")
				addColored(arg.Value)
			}
		}
	}

	if option == 0 {
		return stylist.EchoSliceUntilWidth(&segments1, width), stylist.EchoSliceUntilWidth(&segments2, width)
	} else {
		return stylist.EchoSliceUntilWidth(&segments1, width), ""
	}
}

// ParseAll parses the whole command line.
// The line is added to the history for all valid play commands.
func (this *TCommandLine) ParseAll(line string) {
	trace.Printf("command line, parse all, line is '%s'", line)
	var (
		isInsideQuotes  bool
		isInsidePrecise bool
		isFirstArg      = true
		isArgName       bool
		rangeValues     [2]string
		char            string
		// isRangeTo bool
	)
	var segment string
	var arg GArg
	var kindOfValue TKindOfValue

	// must nil this because it's a full parsing
	this.Args = nil

	storeValue := func() {
		if arg.Kind == NormalArg {
			// trace.Println("store value for normal arg")
			arg.Value = segment
		} else { // tag field arg
			switch kindOfValue {
			case PatternValue:
				// trace.Println("store value for arg, simple")
				arg.FieldValues.PatternValues = append(arg.FieldValues.PatternValues, segment)
			case RangeFromValue:
				// trace.Println("store value for arg, range from")
				rangeValues[0] = segment
			case RangeToValue:
				// trace.Println("store value for arg, range to")
				rangeValues[1] = segment
				arg.FieldValues.RangeValues = append(arg.FieldValues.RangeValues, rangeValues)
			case PreciseValue:
				// trace.Println("store value for arg, precise value")
				arg.FieldValues.PreciseValues = append(arg.FieldValues.PreciseValues, segment)
			}
		}
	}

	onCharSpace := func() {
		if isFirstArg {
			// trace.Println("' ' is command")
			this.Command = LongCommand(segment)
			// trace.Printf("command is '%s'", this.Command)
			segment = ""
			isFirstArg = false
			isArgName = true
		} else {
			if isArgName {
				// trace.Println("' ' end of arg name, without values")
				arg = GArg{Name: segment, Value: TEXT_TRUE}
				this.Args = append(this.Args, arg)
				segment = ""
				isArgName = true
			} else { // arg values
				if isInsidePrecise || isInsideQuotes {
					segment += char
					// trace.Println("' ' inside values")
				} else {
					// trace.Println("' ' end of last value, new arg")
					storeValue()
					this.Args = append(this.Args, arg)
					segment = ""
					isArgName = true
				}
			}
		}
	}

	line = strings.TrimSpace(line)
	this.Text = line
	// trace.Printf("cliargs, parse all, line is '%s'", line)

	for _, r := range line {
		char = string(r)
		// trace.Printf("segment '%s', char '%s'", segment, char)
		switch char {
		case K.DOUBLE_QUOTE:
			if isInsidePrecise {
				segment += char
			} else {
				isInsideQuotes = !isInsideQuotes
			}
			// trace.Printf("is inside quotes: %v", isInsideQuotes)
		case K.CHAR_OPEN_PRECISE:
			isInsidePrecise = true
			kindOfValue = PreciseValue
			// trace.Println("is inside precise")
		case K.CHAR_CLOSE_PRECISE:
			isInsidePrecise = false
			// trace.Println("is outside precise")
		case "=":
			if isInsidePrecise || isInsideQuotes {
				segment += char
			} else {
				// trace.Println("'=' end of arg name, start of values")
				arg = GArg{Name: segment}
				if slices.Contains(args.FieldNamesPlus, segment) {
					// trace.Println("arg kind is tag-field")
					arg.Kind = TagFieldArg
					arg.FieldValues = &TFieldArgValues{}
				} else {
					// trace.Println("arg kind is normal")
					arg.Kind = NormalArg
				}
				segment = ""
				isArgName = false
				kindOfValue = PatternValue
			}
		case ",":
			if isInsidePrecise || isInsideQuotes {
				segment += char
			} else {
				// trace.Println("',' start of another value")
				storeValue()
				segment = ""
				kindOfValue = PatternValue
			}
		case ":":
			if isInsidePrecise || isInsideQuotes {
				segment += char
			} else {
				// trace.Println("':' start of range-to")
				kindOfValue = RangeFromValue
				storeValue()
				segment = ""
				kindOfValue = RangeToValue
			}
		case " ":
			onCharSpace()
		default:
			segment += char
		}
	}
	// at the end, do the same that on char space (use the last arg)
	onCharSpace()
	// DumpAllArgs()
	// this.ColorizeText()
}

func FilterByLastArg() {
	trace.Printf("filter by last arg")
	lastArg := Line.GetLastArg()
	if lastArg == nil {
		trace.Printf("! filter by last arg, error: no args")
		return
	}
	lastArg.Filter()
}

func (this *TCommandLine) Filter() {
	for i := range len(this.Args) {
		arg := &this.Args[i]
		if arg.FieldValues != nil {
			arg.Filter()
		}
	}
}

// GetFirstValue returns the fist pattern. This is used by tagset.
func (this *GArg) GetFirstValue() string {
	return this.FieldValues.PatternValues[0]
}

func (this *GArg) Filter() {
	if this.FieldValues == nil {
		return
	}
	var tmpDbIndexes audiofiles.TDbIndexes
	tmpDbIndexes.CopyFrom(&Line.DbIndexes)
	Line.DbIndexes.Sl = nil // empty it before to refill with filtered values

	containsPattern := func(value *string) bool {
		for i := range len(this.FieldValues.PatternValues) {
			patternValue := this.FieldValues.PatternValues[i]
			if strings.Contains(strings.ToLower(*value), strings.ToLower(patternValue)) {
				return true
			}
		}
		return false
	}

	containsPrecise := func(value *string) bool {
		for i := range len(this.FieldValues.PreciseValues) {
			preciseValue := this.FieldValues.PreciseValues[i]
			if *value == preciseValue {
				return true
			}
		}
		return false
	}

	containsRange := func(value *string) bool {
		valueLower := strings.ToLower(*value)
		for i := range len(this.FieldValues.RangeValues) {
			rangeValueFrom := this.FieldValues.RangeValues[i][0]
			rangeValueTo := this.FieldValues.RangeValues[i][1]
			if valueLower >= rangeValueFrom && valueLower <= rangeValueTo {
				return true
			}
		}
		return false
	}

	if this.Name == a.ANY {
		for _, dbIndex := range tmpDbIndexes.Sl {
			audiof := &audiofiles.Sl[dbIndex]
			for _, value := range []string{audiof.Artist, audiof.Album, audiof.Title} {
				if containsPattern(&value) {
					Line.DbIndexes.AppendIndex(dbIndex)
				}
			}
		}
	} else {
		for _, dbIndex := range tmpDbIndexes.Sl {
			audiof := &audiofiles.Sl[dbIndex]
			value := audiofiles.GetByField(audiof, this.Name)
			if (containsPattern(&value)) || containsPrecise(&value) || containsRange(&value) {
				Line.DbIndexes.AppendIndex(dbIndex)
			}
		}
	}
	trace.Printf("cliargs, arg filter, len from %d to %d", tmpDbIndexes.Len(), Line.DbIndexes.Len())
}

// ArgContains returns true if fieldValue contains the value of the arg or if it is equal to the precise value.
// func ArgContains(fieldValue, argName string) bool {
// 	if IsArg(argName) {
// 		if argName == a.ANY {

// 		} else {
// 			argValue := Args[argName]
// 			if strings.HasPrefix(argValue, K.CHAR_OPEN_PRECISE) {
// 				// trace.Println("is a precise value, '%s', '%s'", argName, argValue)
// 				argValue, _ = strings.CutPrefix(argValue, K.CHAR_OPEN_PRECISE)
// 				argValue, _ = strings.CutSuffix(argValue, K.CHAR_CLOSE_PRECISE)
// 				// trace.Println(" '%s' '%s'", fieldValue, argValue)
// 				return fieldValue == argValue
// 			} else {
// 				return strings.Contains(strings.ToLower(fieldValue), strings.ToLower(argValue))
// 			}
// 		}
// 	}
// 	return false
// }

func DumpAllArgs() {
	trace.Printf("command line, dump all args, command is '%s'", Line.Command)
	for i := range len(Line.Args) {
		arg := &Line.Args[i]
		utils.DumpJsonLog(fmt.Sprintf("arg #%d/%d", i, len(Line.Args)), arg)
	}
}
