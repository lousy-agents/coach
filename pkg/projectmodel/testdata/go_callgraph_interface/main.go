package callgraphinterface

// Greeter is implemented by two unexported types, but no code converts
// either to an interface, so neither can be the value a call through a
// Greeter dispatches to.
type Greeter interface {
	Greet()
}

type realGreeter struct{}

func (realGreeter) Greet() {}

type otherGreeter struct{}

func (otherGreeter) Greet() {}

// CallInterface dispatches through the Greeter interface value g: the
// concrete receiver is unknown until runtime.
func CallInterface(g Greeter) {
	g.Greet()
}
