package typedef

type TCommand struct {
	Key  string
	Desc string
	Func func()
}
