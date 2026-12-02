package history

import (
	"fmt"
	"testing"
)

var (
	Text     string
	item     TItem
	voidItem TItem
)

func TestHistory(t *testing.T) {
	Text = "ciao"
	appendNewItem()

	Text = "come-va"
	appendNewItem()

	fmt.Println("append a new item")
	Append(voidItem)
	pr()

	Text = "va-bene"
	getPrev()
	getPrev()
	getPrev()

	fmt.Println("set last item")
	item.Text = Text
	SetLastItem(item)
	pr()

	////////////////////////////

	getNext()
	getNext()
	getNext()
}

func pr() {
	fmt.Printf("%d %d %v\n", pos, len(Items), Items)
}

func appendNewItem() {
	fmt.Println("append a new item")
	Append(voidItem)
	pr()
	if IsLast() {
		fmt.Println("edit new item")
		item.Text = Text
		UpdateCurrentItem(item)
	}
	pr()
}

func getPrev() {
	fmt.Println("get prev", GetPrev(), pos)
	if IsLast() {
		fmt.Println("edit new item")
		item.Text = Text
		UpdateCurrentItem(item)
		pr()
	}
}

func getNext() {
	item = GetNext()
	fmt.Println("get next", item.Text, pos)
}
