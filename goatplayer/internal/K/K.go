package K

/// Files and dirs

const (
	DIR_CONFIG = "config/"
	DIR_DATA   = "data/"
	DIR_LOG    = "log/"

	FILE_AUDIOFILES      = DIR_DATA + "audiofiles.txt"
	FILE_KIDLISTS        = DIR_DATA + "kidlists.txt"
	FILE_MPV_PLAYLIST    = DIR_DATA + "mpv_playlist.txt"
	FILE_LOG             = DIR_LOG + "log.txt"
	FILE_ERRLOG          = DIR_LOG + "errlog.txt"
	FILE_CONFIG_MUSICDIR = DIR_CONFIG + "musicdir.json"
	FILE_CONFIG_UIPL     = DIR_CONFIG + "ui_pl.json"
	FILE_CONFIG_HISTORY  = DIR_CONFIG + "history.json"
	FILE_CONFIG_COLORS   = DIR_CONFIG + "colors.json"
	FILE_CONFIG_SETS     = DIR_CONFIG + "sets.json"

	PERM_DIR       = 0774
	PERM_OPEN_FILE = 0774
	// TEST_CHDIR     = "../../.."
	TEST_CHDIR = "../.."
)

// Tput
const (
	TPUT_SC    = "\x1b7"
	TPUT_RC    = "\x1b8"
	TPUT_CIVIS = "\x1b[?25l"
	TPUT_CNORM = "\x1b[?12l\x1b[?25h"
)

// Styles

type EAlignment uint16

const (
	ALIGN_LEFT EAlignment = iota
	ALIGN_RIGHT
	ALINGN_CENTER
)

const (
	CLR = "\x1b[38;5;%d;48;5;%dm" // color

	FONT_NORMAL         = ""
	FONT_BOLD           = "\x1b[1m"
	FONT_BOLD_UNDERLINE = "\x1b[1m\x1b[4m"
	FONT_ITALIC         = "\x1b[3m"
	FONT_UNDERLINE      = "\x1b[4m"
	FONT_RESET          = "\x1b[0m"
	FONT_BLINK          = "\x1b[5m"

	DC_RESET       = "\x1b[0m"
	DC_BOLD        = "\x1b[1m"
	DC_ITALIC      = "\x1b[3m"
	DC_BOLD_ITALIC = "\x1b[1;3m"
	DC_UNDERLINE   = "\x1b[4m"
)

/// Settings

const (
	SET_ON         = "On"
	SET_OFF        = "Off"
	SET_YES        = "Yes"
	SET_NO         = "No"
	SET_REPEAT_OFF = "No"
	SET_REPEAT_1   = "1"
	SET_REPEAT_ALL = "All"

	SET_POS_REPEAT_OFF uint16 = 0
	SET_POS_REPEAT_1   uint16 = 1
	SET_POS_REPEAT_ALL uint16 = 2
)

///

const (
	UNKNOWN_GENRE  = "Unknown genre"
	UNKNOWN_ARTIST = "Unknown artist"
	UNKNOWN_ALBUM  = "Unknown album"
	UNKNOWN_TITLE  = "Unknown title"
	UNKNOWN_YEAR   = "Unknown year"
)

///

const (
	UNSET       uint16 = 65535
	NEVERSET    uint16 = 65534
	OUT_OF_PAGE uint16 = 65535
	UNDEF              = "UNDEFINED"
	UNSET_S            = "UNSET"
	NONE               = "NONE"
)

const (
	CONSOLE_PROMPT = DC_BOLD + "console>" + DC_RESET
)
