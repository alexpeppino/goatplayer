package json

import (
	"encoding/json"
	"fmt"
	"goatplayer/internal/K"
	"goatplayer/internal/trace"
	"os"
)

// WriteJSON: indent using only newlines.
func WriteJSON(filename string, x any, indent bool) {
	trace.Println("write json to file", filename)
	fd, _ := os.OpenFile(filename, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, K.PERM_OPEN_FILE)
	defer fd.Close()
	var by []byte
	if indent {
		by, _ = json.MarshalIndent(x, "", "")
	} else {
		by, _ = json.Marshal(x)
	}
	fmt.Fprint(fd, string(by))
}

func ReadJSON(filename string, x any) {
	trace.Println("read json from file", filename)
	by, _ := os.ReadFile(filename)
	json.Unmarshal([]byte(by), &x)
}
