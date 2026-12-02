package args

import "slices"

// commands
const (
	PLAY      = "play"
	VIEW      = "view"
	RELOAD    = "reload"
	LIST      = "list"
	ALIAS     = "alias"
	HELP      = "help"
	KEYS      = "keys"
	QUIT      = "quit"
	NEW       = "new"
	FIELD     = "field"
	OPEN      = "open"
	SET       = "set"
	UNSET     = "unset"
	TAGSET    = "tagset"
	ADD       = "add"
	INSERT    = "insert"
	HISTORY   = "history"
	EQUALIZER = "equalizer"
)

// arguments
const (
	ARTIST   = "artist"
	ALBUM    = "album"
	COMPOSER = "composer"
	TITLE    = "title"
	GENRE    = "genre"
	YEAR     = "year"
	FILE     = "file"
	ANY      = "any"
	DBINDEX  = "dbindex"
	THEME    = "theme"
	REDRAW   = "redraw"
	SHUFFLE  = "shuffle"
	FOLDED   = "folded"
	UNFOLDED = "unfolded"
)

// values
const (
	DELAY    = "delay"
	SPEED    = "speed"
	SECONDS  = "seconds"
	POS      = "pos"
	REPEAT   = "repeat"
	NO       = "no"
	YES      = "yes"
	ON       = "on"
	OFF      = "off"
	ONE      = "1"
	ALL      = "all"
	SELECTED = "selected"
)

type mp1 map[string][]string

var (
	Arguments      = make(mp1)
	OnlySetArgs    = make(mp1)
	Values         = make(mp1)
	Commands       = []string{PLAY, VIEW, NEW, ALIAS, KEYS, HELP, QUIT, SET, TAGSET, ADD, INSERT, HISTORY, EQUALIZER}
	FieldNames     = []string{GENRE, ARTIST, ALBUM, COMPOSER, YEAR, TITLE}
	FieldNamesPlus = slices.Concat([]string{ANY, FILE}, FieldNames)
	OnlySet        = []string{SHUFFLE, REPEAT, UNFOLDED, FOLDED}
)

func init() {
	// these are also for the VIEW
	Arguments[PLAY] = slices.Concat([]string{SPEED, SECONDS, POS, SHUFFLE, UNFOLDED, FOLDED}, FieldNamesPlus)

	Arguments[TAGSET] = slices.Concat([]string{DBINDEX, SELECTED, ALL}, FieldNames)
	Arguments[NEW] = []string{LIST}
	Arguments[SET] = []string{ALIAS, REPEAT, THEME, REDRAW}
	Arguments[UNSET] = []string{ALIAS}
	OnlySetArgs[TAGSET] = []string{SELECTED, ALL}
	OnlySetArgs[SET] = []string{THEME}
	Values[FIELD] = []string{GENRE, ARTIST, ALBUM, COMPOSER}
	Values[REPEAT] = []string{NO, ONE, ALL}

	slices.Sort(Commands)
	slices.Sort(FieldNames)
	slices.Sort(FieldNamesPlus)
	slices.Sort(Arguments[PLAY])
	slices.Sort(Values[FIELD])
}

// IsCommand returns true is cmd is a command.
func IsCommand(cmd string) bool {
	return slices.Contains(Commands, cmd)
}

func IsArgument(cmd, arg string) bool {
	if sl, ok := Arguments[cmd]; ok {
		return slices.Contains(sl, arg)
	}
	return false
}

func IsValue(arg, value string) bool {
	if sl, ok := Values[arg]; ok {
		return slices.Contains(sl, value)
	}
	return false
}
