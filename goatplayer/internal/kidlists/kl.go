package kidlists

import "goatplayer/internal/trace"

func TraceLists() {
	trace.Printf("-- tracing kidlists, there are %d lists", len(Kidlists))
	trace.Println("list map:", MpLists)
	trace.Println("kidlists: ", Kidlists)
	for _, list := range Kidlists {
		trace.Println(list)
	}
}
