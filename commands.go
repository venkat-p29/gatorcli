package main

import (
	"fmt"
)

type command struct {
	name string
	args []string
}

type commands struct {
	cmdHandler  map[string]func(*state, command) error
}

func (c *commands) run(st *state, cmd command) error {
	handlerFunc, exists := c.cmdHandler[cmd.name]
	if !exists {
		return fmt.Errorf("`%v` command does not exist", cmd.name)
	}
	return handlerFunc(st, cmd)
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.cmdHandler[name] = f
}
