package K

// ▁ ▂ ▃ ▄ ▅ ▆ ▇ █

// █ ▉ ▊ ▋ ▌ ▍ ▎ ▏

const (
	CHAR_UPPER_HALF_BLOCK = "▀"
	CHAR_LOWER_HALF_BLOCK = "▄"
	CHAR_FULL_BLOCK       = "█"
	CHAR_TRIANGLE_RIGHT   = "▶"
	CHAR_TRIANGLE_LEFT    = "◀"
	CHAR_TRIANGLE_DOWN    = "▼"
	DOT                   = "•"
	CHAR_OPEN_PRECISE     = "⟨"
	CHAR_CLOSE_PRECISE    = "⟩"

	// CHAR_BRAI_4  = "⠁"
	// CHAR_BRAI_3  = "⠂"
	// CHAR_BRAI_2  = "⠄"
	// CHAR_BRAI_1  = "⡀"
	// CHAR_BRAI_4p = "⡇"
	// CHAR_BRAI_3p = "⡆"
	// CHAR_BRAI_2p = "⡄"
	// CHAR_BRAI_1p = "⡀"
	// CHAR_BRAI_4n = "⠁"
	// CHAR_BRAI_3n = "⠃"
	// CHAR_BRAI_2n = "⠇"
	// CHAR_BRAI_1n = "⡇"

	CHAR_BRAI_4  = "⠁"
	CHAR_BRAI_3  = "⠂"
	CHAR_BRAI_2  = "⠄"
	CHAR_BRAI_1  = "⡀"
	CHAR_BRAI_4p = "⣿"
	CHAR_BRAI_3p = "⣶"
	CHAR_BRAI_2p = "⣤"
	CHAR_BRAI_1p = "⣀"
	CHAR_BRAI_4n = "⠉"
	CHAR_BRAI_3n = "⠛"
	CHAR_BRAI_2n = "⠿"
	CHAR_BRAI_1n = "⣿"
)

var (
	CHAR_V = [8]string{"▁", "▂", "▃", "▄", "▅", "▆", "▇", "█"}
)

/*

⠁⠂⠃⠄⠅⠆⠇⠈⠉⠊⠋⠌⠍⠎⠏⠐⠑⠒⠓⠔⠕⠖⠗⠘⠙⠚⠛⠜⠝⠞⠟⠠⠡⠢⠣⠤⠥⠦⠧⠨⠩⠪⠫⠬⠭⠮⠯⠰⠱⠲⠳⠴⠵⠶⠷⠸⠹⠺⠻⠼⠽⠾⠿⡀
⡁⡂⡃⡄⡅⡆⡇⡈⡉⡊⡋⡌⡍⡎⡏⡐⡑⡒⡓⡔⡕⡖⡗⡘⡙⡚⡛⡜⡝⡞⡟⡠⡡⡢⡣⡤⡥⡦⡧⡨⡩⡪⡫⡬⡭⡮⡯⡰⡱⡲⡳⡴⡵⡶⡷⡸⡹⡺⡻⡼⡽⡾⡿⢀
⢁⢂⢃⢄⢅⢆⢇⢈⢉⢊⢋⢌⢍⢎⢏⢐⢑⢒⢓⢔⢕⢖⢗⢘⢙⢚⢛⢜⢝⢞⢟⢠⢡⢢⢣⢤⢥⢦⢧⢨⢩⢪⢫⢬⢭⢮⢯⢰⢱⢲⢳⢴⢵⢶⢷⢸⢹⢺⢻⢼⢽⢾⢿⣀
⣁⣂⣃⣄⣅⣆⣇⣈⣉⣊⣋⣌⣍⣎⣏⣐⣑⣒⣓⣔⣕⣖⣗⣘⣙⣚⣛⣜⣝⣞⣟⣠⣡⣢⣣⣤⣥⣦⣧⣨⣩⣪⣫⣬⣭⣮⣯⣰⣱⣲⣳⣴⣵⣶⣷⣸⣹⣺⣻⣼⣽⣾⣿


echo "⣀⠤⠒⠉⠉⠒⠤⣀"
           ⠉⠒⠤⣀
                ⠉⠒⠤⣀
echo -e  "\e[1m⠁⠂⠄⡀"; echo -e "\e[0m    ⠁⠂⠄⡀"; echo -e "\e[1m        ⠁⠂⠄⡀"
\e[1m

echo -e  "\e[1m32 bands equalizer"
echo "12345678901234567890123456789012"
echo "⠁⠂⠄⡀"
echo "    ⠁⠂⠄⡀"
echo "        ⠁⠂⠄⡀"
echo "            ⠁⠂⠄⡀"
echo "                ⠁⠂⠄⡀"
echo "                    ⠁⠂⠄⡀"
echo "                        ⠁⠂⠄⡀"
echo "                            ⠁⠂⠄⡀"

echo
echo
echo -e  "\e[1m32 bands equalizer"
echo "1 2 3 4 5 6 7 8 9 0 1 2 3 4 5 6 7 8 9 0 1 2 3 4 5 6 7 8 9 0 1 2"
echo "⠁ ⠂ ⠄ ⡀"
echo "        ⠁ ⠂ ⠄ ⡀"
echo "                ⠁ ⠂ ⠄ ⡀"
echo "                        ⠁ ⠂ ⠄ ⡀"
echo "                                ⠁ ⠂ ⠄ ⡀"
echo "                                        ⠁ ⠂ ⠄ ⡀"
echo "                                                ⠁ ⠂ ⠄ ⡀"
echo "                                                        ⠁ ⠂ ⠄ ⡀"
echo
echo



*/

var GoatLogo = `
▄▀▀▀▀  ▄▀▀▀▀▄ ▄▀▀▀▀▄ ▀▀▀█▀▀▀
█      █     █ █▄▄▄▄█  ▀ █ ▀
█   ▀█ █     █ █    █    █
▀▄▄▄▄▀ ▀▄▄▄▄▀ █    █    █

`

// Frames
//
// 0	up-left
// 1	up-right
// 2	down-left
// 3	down-right
// 4	vertical
// 5	horizontal
type TFrames struct {
	Bold          [6]string
	Light         [6]string
	Double        [6]string
	Empty         [6]string
	Light_rounded [6]string
}

var Frames = TFrames{
	Bold:          [6]string{"┏", "┓", "┗", "┛", "┃", "━"},
	Light:         [6]string{"┌", "┐", "└", "┘", "│", "─"},
	Double:        [6]string{"╔", "╗", "╚", "╝", "║", "═"},
	Empty:         [6]string{" ", " ", " ", " ", " ", " "},
	Light_rounded: [6]string{"╭", "╮", "╰", "╯", "│", "─"}}

// ├ BOX_VERT_RIGHT
// ┤ BOX_VERT_LEFT
