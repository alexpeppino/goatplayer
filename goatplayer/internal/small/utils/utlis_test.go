package utils

import (
	"fmt"
	"testing"
)

func TestXxx(t *testing.T) {
	var hun uint16 = 89
	fmt.Println(hun, HunToStr(hun))
	hun = 112
	fmt.Println(hun, HunToStr(hun))
}
