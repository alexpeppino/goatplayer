package linereader

import "goatplayer/internal/K"

var Keymap map[string]string

func init() {

	Keymap = map[string]string{
		K.SPACE:           "Space",
		K.ARROW_LEFT:      "◄",
		K.ARROW_RIGHT:     "►",
		K.ARROW_UP:        "▲",
		K.ARROW_DOWN:      "▼",
		K.HOME:            "Home",
		K.END:             "End",
		K.PAGE_UP:         "PgUp",
		K.PAGE_DOWN:       "PgDn",
		K.ALT_PAGE_UP:     "Alt + PgUp",
		K.ALT_PAGE_DOWN:   "Alt + PgDn",
		K.ALT_HOME:        "Alt + Home",
		K.ALT_END:         "Alt + End",
		K.ALT_ARROW_UP:    "Alt + ▲",
		K.ALT_ARROW_DOWN:  "Alt + ▼",
		K.ALT_ARROW_LEFT:  "Alt + ◄",
		K.ALT_ARROW_RIGHT: "Alt + ►",

		K.ALT_A:       "Alt + a",
		K.ALT_B:       "Alt + b",
		K.ALT_C:       "Alt + c",
		K.ALT_D:       "Alt + d",
		K.ALT_E:       "Alt + e",
		K.ALT_F:       "Alt + f",
		K.ALT_G:       "Alt + g",
		K.ALT_H:       "Alt + h",
		K.ALT_I:       "Alt + i",
		K.ALT_J:       "Alt + j",
		K.ALT_K:       "Alt + k",
		K.ALT_L:       "Alt + l",
		K.ALT_M:       "Alt + m",
		K.ALT_N:       "Alt + n",
		K.ALT_O:       "Alt + o",
		K.ALT_P:       "Alt + p",
		K.ALT_Q:       "Alt + q",
		K.ALT_R:       "Alt + r",
		K.ALT_S:       "Alt + s",
		K.ALT_T:       "Alt + t",
		K.ALT_U:       "Alt + u",
		K.ALT_V:       "Alt + v",
		K.ALT_W:       "Alt + w",
		K.ALT_X:       "Alt + x",
		K.ALT_Y:       "Alt + y",
		K.ALT_Z:       "Alt + z",
		K.ALT_SHIFT_Q: "Alt + Q",

		K.ESC:            "Esc",
		K.ENTER:          "Enter",
		K.TAB:            "Tab",
		K.KEYB_SHIFT_TAB: "S+Tab",

		K.F1:      "F1",
		K.F2:      "F2",
		K.F3:      "F3",
		K.F4:      "F4",
		K.F5:      "F5",
		K.F6:      "F6",
		K.F7:      "F7",
		K.F8:      "F8",
		K.CTRL_F1: "Ctrl + F1",
		K.CTRL_F2: "Ctrl + F2",
		K.CTRL_F3: "Ctrl + F3",
		K.CTRL_F4: "Ctrl + F4",
		K.CTRL_F5: "Ctrl + F5",
		K.CTRL_F6: "Ctrl + F6",
		K.CTRL_F7: "Ctrl + F7",
		K.CTRL_F8: "Ctrl + F8",

		K.MOUSE_B1_DOWN:      "M1",
		K.MOUSE_B1_UP:        "M1▲",
		K.MOUSE_B3_DOWN:      "M3",
		K.MOUSE_CTRL_B3_DOWN: "Ctrl + M3",
		K.MOUSE_WHEELUP:      "MW▲",
		K.MOUSE_WHEELDOWN:    "MW▼",
		K.MOUSE_B3_UP:        "M3▲"}
}

func GetKeyName(key string) string {
	if desc, ok := Keymap[key]; ok {
		return desc
	}
	return key
}
