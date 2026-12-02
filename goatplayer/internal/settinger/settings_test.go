package settinger

import (
	"fmt"
	"testing"
)

func TestXxx(t *testing.T) {
	var set TSettings
	set.Init()
	fmt.Println(set)
	set.Seconds.Pos = 58
	set.Seconds.Plus()
	fmt.Println(set)
	fmt.Printf("'%s'\n", set.Seconds.GetValueS())
	set.Seconds.Plus()
	fmt.Println(set)
	set.Seconds.Plus()
	fmt.Println(set)
	fmt.Println(set)

	set.Listview.Plus()
	fmt.Println(set)
	set.Listview.Plus()
	fmt.Println(set)
	set.Listview.Minus()
	fmt.Println(set)
	set.Listview.Plus()
	fmt.Println(set)
	fmt.Printf("'%s'\n", set.Listview.GetValueS())
}
