package K

/// Input

const (
	ESC          = "\x1b"
	SPACE        = " "
	BACKSPACE    = "\x7f"
	ENTER        = "\n"
	TAB          = "\t"
	DOUBLE_QUOTE = "\""
	DELETE       = "\x1b[3~"
	F1           = "\x1bOP"
	F2           = "\x1bOQ"
	F3           = "\x1bOR"
	F4           = "\x1bOS"
	F5           = "\x1b[15~"
	F6           = "\x1b[17~"
	F7           = "\x1b[18~"
	F8           = "\x1b[19~"

	CTRL_F1 = "\x1b[1;5P"
	CTRL_F2 = "\x1b[1;5Q"
	CTRL_F3 = "\x1b[1;5R"
	CTRL_F4 = "\x1b[1;5S"
	CTRL_F5 = "\x1b[15;5~"
	CTRL_F6 = "\x1b[17;5~"
	CTRL_F7 = "\x1b[18;5~"
	CTRL_F8 = "\x1b[19;5~"

	KEYB_CSI       = "\x1b["
	KEYB_OSC       = "\x1b]"
	KEYB_SHIFT_TAB = "\x1b[Z"
	ARROW_UP       = "\x1b[A"
	ARROW_DOWN     = "\x1b[B"
	ARROW_LEFT     = "\x1b[D"
	ARROW_RIGHT    = "\x1b[C"

	INSERT    = "\x1b[2~"
	HOME      = "\x1b[H"
	END       = "\x1b[F"
	PAGE_UP   = "\x1b[5~"
	PAGE_DOWN = "\x1b[6~"

	ALT_ARROW_UP    = "\x1b[1;3A"
	ALT_ARROW_DOWN  = "\x1b[1;3B"
	ALT_ARROW_LEFT  = "\x1b[1;3D"
	ALT_ARROW_RIGHT = "\x1b[1;3C"

	ALT_INS       = "\x1b[2;3~"
	ALT_DEL       = "\x1b[3;3~"
	ALT_HOME      = "\x1b[1;3H"
	ALT_END       = "\x1b[1;3F"
	ALT_PAGE_UP   = "\x1b[5;3~"
	ALT_PAGE_DOWN = "\x1b[6;3~"

	ALT_A       = "\x1ba"
	ALT_B       = "\x1bb"
	ALT_C       = "\x1bc"
	ALT_D       = "\x1bd"
	ALT_E       = "\x1be"
	ALT_F       = "\x1bf"
	ALT_G       = "\x1bg"
	ALT_H       = "\x1bh"
	ALT_I       = "\x1bi"
	ALT_J       = "\x1bj"
	ALT_K       = "\x1bk"
	ALT_L       = "\x1bl"
	ALT_M       = "\x1bm"
	ALT_N       = "\x1bn"
	ALT_O       = "\x1bo"
	ALT_P       = "\x1bp"
	ALT_Q       = "\x1bq"
	ALT_R       = "\x1br"
	ALT_S       = "\x1bs"
	ALT_T       = "\x1bt"
	ALT_U       = "\x1bu"
	ALT_V       = "\x1bv"
	ALT_W       = "\x1bw"
	ALT_X       = "\x1bx"
	ALT_Y       = "\x1by"
	ALT_Z       = "\x1bz"
	ALT_SHIFT_Q = "\x1bQ"

	// 	"\x1bw" ( 2)    "\x1bw" ( 2)
	// "\x1be" ( 2)    "\x1be" ( 2)
	//    "\x1br" ( 2)    "\x1br" ( 2)
	//    "\x1bè" ( 3)    "\x1bè" ( 3)
	//    "\x1b+" ( 2)    "\x1b+" ( 2)

	//    "\x1bW" ( 2)    "\x1bW" ( 2)
	//    "\x1bE" ( 2)    "\x1bE" ( 2)
	//    "\x1bR" ( 2)    "\x1bR" ( 2)
	//    "\x1bé" ( 3)    "\x1bé" ( 3)
	//    "\x1b*" ( 2)    "\x1b*" ( 2)

)

/// Mouse input

const (
	MOUSE_B1_DOWN   = "\x1b[<0M"
	MOUSE_B1_UP     = "\x1b[<0m"
	MOUSE_B2_DOWN   = "\x1b[<1M"
	MOUSE_B2_UP     = "\x1b[<1m"
	MOUSE_B3_DOWN   = "\x1b[<2M"
	MOUSE_B3_UP     = "\x1b[<2m"
	MOUSE_WHEELUP   = "\x1b[<64M"
	MOUSE_WHEELDOWN = "\x1b[<65M"

	MOUSE_CTRL_B1_DOWN   = "\x1b[<16M"
	MOUSE_CTRL_B1_UP     = "\x1b[<16m"
	MOUSE_CTRL_B2_DOWN   = "\x1b[<17M"
	MOUSE_CTRL_B2_UP     = "\x1b[<17m"
	MOUSE_CTRL_B3_DOWN   = "\x1b[<18M"
	MOUSE_CTRL_B3_UP     = "\x1b[<18m"
	MOUSE_CTRL_WHEELUP   = "\x1b[<80M"
	MOUSE_CTRL_WHEELDOWN = "\x1b[<81M"
	//	keypad 2-chars
	MOUSE_ON           = "\x1b[?1000;1006;1015h"
	MOUSE_OFF          = "\x1b[?1000;1006;1015l"
	MOUSE_TRACKING_ON  = "\x1b[?1002h"
	MOUSE_TRACKING_OFF = "\x1b[?1002l"
)

/// Input type

const (
	INPUT_MOUSE = iota
	INPUT_KEYBOARD
	INPUT_KEYBOARD_ALT
	INPUT_KEYBOARD_F
	INPUT_KEYBOARD_CTRL
)
