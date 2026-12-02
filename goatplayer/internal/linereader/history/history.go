package history

import (
	"goatplayer/internal/K"
	"goatplayer/internal/K/args"
	"goatplayer/internal/small/json"
	"goatplayer/internal/trace"
	"os"
	"slices"
	"strings"
)

type TItem struct {
	Text        string `json:"t"`
	ArgStartPos uint16 `json:"s"`
	LeftLimit   uint16 `json:"l"`
	// ColoredText string
	// Filename    string
	// Filetime    uint16
}

var (
	Items []TItem
	pos   int
)

func init() {
	pos = -1
}

func Append(item TItem) {
	// trace.Printf("history, append item '%s'", item.Text)
	Items = append(Items, item)
	pos = GetLen() - 1
}

func IsLast() bool {
	return pos == GetLen()-1
}

func UpdateCurrentItem(item TItem) {
	Items[pos] = item
}

func SetLastItem(item TItem) {
	trace.Printf("history, set last item, '%s'", item.Text)
	Items[GetLen()-1] = item
}

// Purge eliminates the items with an empty text and the preceeding duplicates.
func Purge() {
	trace.Printf("history, purge")
	tmpItems := make([]TItem, len(Items))
	mpItems := make(map[string]struct{})
	copy(tmpItems, Items)
	Items = nil
	for i := len(tmpItems) - 1; i >= 0; i-- {
		tmpItem := &tmpItems[i]
		if strings.HasPrefix(tmpItem.Text, args.PLAY) || strings.HasPrefix(tmpItem.Text, args.VIEW) {
			if _, ok := mpItems[tmpItem.Text]; ok {
				continue
			}
			Append(*tmpItem)
			mpItems[tmpItem.Text] = struct{}{}
		}
	}
	slices.Reverse(Items)
}

type TCfg struct{}

var Cfg TCfg

// SaveConfig
func (this *TCfg) SaveConfig() {
	trace.Println("history, save data to file, len is", GetLen())
	if GetLen() > 0 {
		json.WriteJSON(K.FILE_CONFIG_HISTORY, &Items, true)
	}
}

func (this *TCfg) LoadConfig() string {
	filename := K.FILE_CONFIG_HISTORY
	var answer string
	if _, err := os.Stat(filename); err == nil {
		json.ReadJSON(filename, &Items)
		trace.Println("history, load config, file exists")
		answer = "History: config file exists; load config file."
	} else {
		trace.Println("history, load config, file does not exist")
		answer = "History: config file does not exist."
	}
	return answer
}

func (this *TCfg) UseDefaultValues() {

}

func DeleteLastItem() {
	trace.Printf("history, delete last item")
	le := GetLen()
	Items = Items[:le-1]
}

func GetLen() int {
	return len(Items)
}

func GetNext() TItem {
	if pos < GetLen()-1 {
		pos++
	}
	return Items[pos]
}

func GetPrev() TItem {
	if pos > 0 {
		pos--
	}
	return Items[pos]
}

func ResetPos() {
	pos = GetLen() - 1
}

func ResetItems() {
	Items = nil
	ResetPos()
}
