package commands

import (
	"fmt"
	"strings"
)

// Command type represents a particular handler, eg : Dashboard, DashboardFolder, etc.
// For each handler, you will create a command constant.
type Command int

const (
	Invalid Command = iota
	ExampleCommand
)

var commandLookup = map[string]Command{
	"example": ExampleCommand,
}

var commandNames = func() map[Command]string {
	m := make(map[Command]string)
	for name, cmd := range commandLookup {
		m[cmd] = name
	}
	return m
}()

func (c Command) String() string {
	if name, exists := commandNames[c]; exists {
		return name
	}
	return "unknown"
}

func ParseCommand(input string) (*Command, error) {
	if cmd, exists := commandLookup[strings.ToLower(input)]; exists {
		return &cmd, nil
	}
	invalid := Invalid
	return &invalid, fmt.Errorf("invalid command: %s", input)
}
