package linereader

// IBehavior functions return a bool: true is the function has done something,
// or when the caller has to return.
type IBehavior interface {
	onKeyEnter() bool
	onKeyEsc() bool
	onCharEqual() bool
	onArrowUp() bool
	onArrowDown() bool
	onCharComma() bool
	onCharColon() bool
	onCharSpace() bool
	onNewChar() bool
	getName() string
}

var Behaviors struct {
	Play    GPlayBeh
	Tagset  GTagsetBeh
	Set     GSetBeh
	Text    GBehText
	Command GCommandBeh
}

type GBehavior struct {
	name string
}

func (this *GBehavior) onKeyEsc() bool    { return false }
func (this *GBehavior) onCharEqual() bool { return false }
func (this *GBehavior) onCharComma() bool { return false }
func (this *GBehavior) onCharColon() bool { return false }
func (this *GBehavior) getName() string   { return this.name }

func init() {
	Behaviors.Play.name = "play"
	Behaviors.Tagset.name = "tagset"
	Behaviors.Text.name = "text"
	Behaviors.Command.name = "command"
}

var activeBeh IBehavior = &Behaviors.Play
