package callgraphinterface

// Greeter has no implementation anywhere in the program, so a call through
// a Greeter value has no function it could reach.
type Greeter interface {
	Greet()
}

// CallInterface dispatches through the Greeter interface value g.
func CallInterface(g Greeter) {
	g.Greet()
}
