package greeter

// Greet is provided by a separate module in the go.work workspace.
func Greet() string {
	return "go-gowork app (greeter module)"
}
