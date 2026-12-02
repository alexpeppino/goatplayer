package commandline

import (
	"goatplayer/internal/K"
	a "goatplayer/internal/K/args"
	"goatplayer/internal/trace"
	"strings"
)

// p artist=aaa,bbb,"cc c",[ddd],a:z
// p artist=«Pink Floyd» album=«Wish You Where Here»,more,wall title=a:c

var (
	Command         string
	Args            = make(map[string]string)
	ArgNames        []string
	RawArgs         []string
	MpShortCommand  = make(map[string]string)
	CommandLine     string
	PlayCommandLine string
)

const (
	TEXT_TRUE = "{true}"
)

func init() {
	MpShortCommand["a"] = a.ALIAS
	MpShortCommand["p"] = a.PLAY
	MpShortCommand["v"] = a.VIEW
	MpShortCommand["h"] = a.HELP
	MpShortCommand["k"] = a.KEYS
	MpShortCommand["q"] = a.QUIT
}

func LongCommand(short string) string {
	if long, ok := MpShortCommand[short]; ok {
		return long
	}
	return short
}

func Parse(line string) {
	ParseArguments(line)
	ParseValues(RawArgs)
}

type TKindOfValue uint16

const (
	PatternValue TKindOfValue = iota
	PreciseValue
	RangeFromValue
	RangeToValue
)

func ParseValues(list []string) {
	ArgNames = nil
	Command = list[0]
	ArgNames = append(ArgNames, Command)
	Args = make(map[string]string)
	// fmt.Println("command:", command)

	for _, arg := range list[1:] {
		if index := strings.Index(arg, "="); index != -1 {
			name := arg[:index]
			value := arg[index+1:]
			Args[name] = value
			ArgNames = append(ArgNames, arg[:index])
			// new
			Line.AppendArg(name, value)
		} else {
			Args[arg] = TEXT_TRUE
			ArgNames = append(ArgNames, arg)
			// new
			Line.AppendArg(arg, TEXT_TRUE)
		}
	}
	trace.Printf("parse values, command %#v, args %#v", Command, Args)
}

func ParseOnlyCommand(line string) {
	index := strings.Index(line, " ")
	if index != -1 {
		Line.Command = line[:index]
	} else {
		Line.Command = line
	}
}

func ParseArguments(line string) {
	line = strings.TrimSpace(line)
	trace.Printf("parse arguments, trimmed line is '%s'", line)
	// fmt.Println("parse line:", line)
	var isInsideQuotes, isInsidePrecise bool
	RawArgs = nil
	var rawArg string
	for _, r := range line {
		// fmt.Println(string(c))
		c := string(r)
		switch c {
		case " ":
			// fmt.Println("space found")
			// fmt.Println("is inside quotes:", isInsideQuotes)
			if isInsideQuotes || isInsidePrecise {
				rawArg += string(c)
			} else {
				RawArgs = append(RawArgs, rawArg)
				rawArg = ""
			}
		case K.CHAR_OPEN_PRECISE:
			isInsidePrecise = true
			rawArg += string(c)
		case K.CHAR_CLOSE_PRECISE:
			isInsidePrecise = false
			rawArg += string(c)
		case "\"":
			// rawArg += string(c)
			if !isInsidePrecise {
				isInsideQuotes = !isInsideQuotes
			}
			// fmt.Println("quote found. is inside quotes:", isInsideQuotes)
		default:
			rawArg += string(c)
		}
	}
	RawArgs = append(RawArgs, rawArg)
	// fmt.Printf("rawParse: %#v\n", rawArgs)
}

func IsArg(name string) (bool, *GArg) {
	arg := Line.GetArg(name)
	if arg != nil && arg.Value != TEXT_TRUE {
		return true, arg
	}
	return false, nil
}

func IsSet(name string) bool {
	return Line.GetArg(name) != nil
}

// func ArgEqualOrLessThen(field, name string) bool {
// 	if IsArg(name) {
// 		// fmt.Println(strings.ToLower(field), strings.ToLower(args[name]))
// 		value := strings.ToLower(field)
// 		if value == "0" {
// 			return false
// 		}
// 		return value <= strings.ToLower(Args[name])
// 	}
// 	return false
// }

// func ArgEqualOrGreaterThen(field, name string) bool {
// 	if IsArg(name) {
// 		return strings.ToLower(field) >= strings.ToLower(Args[name])
// 	}
// 	return false
// }

func GetLastArg() (string, string) {
	name := ArgNames[len(ArgNames)-1]
	return name, Args[name]
}
