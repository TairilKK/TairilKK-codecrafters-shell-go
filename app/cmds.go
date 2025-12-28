package main

type Command = func(string)

var Builtins = make(map[string]Command)

func RegisterCommands() {
	Builtins["exit"] = Exit
	Builtins["echo"] = Echo
	Builtins["type"] = TypeCommand
	Builtins["pwd"] = Pwd
	Builtins["cd"] = Cd
}
