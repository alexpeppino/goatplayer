package json

import (
	"fmt"
	"testing"
)

func TestXxx(t *testing.T) {
	var sl []string
	sl = append(sl, "ciao", "come", "stai")
	WriteJSON("test.json", sl, true)

	sl = nil
	ReadJSON("test.json", &sl)
	fmt.Println(sl)
}
