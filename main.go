package main

import (
	"errors"
	"os"
	"fmt"
	"github.com/skookum-ua/BlogAggregator/internal/config"
)

type state struct{
	conf *config.Config
}

type command struct{
	name string
	args []string
}

type commands struct{
	commands map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	f:= c.commands[cmd.name]
	err := f(s, cmd)
	if err != nil {
		return err
	}
	return nil
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.commands[name] = f
}

func handlerLogin (s *state, cmd command) error {
	if len(cmd.args) == 0 {
		err := errors.New("no arguments")
		return err
	}
	err := s.conf.SetUser(cmd.args[0])
	if err != nil {
			return err
		}
	fmt.Printf("%s\n",s.conf.Username)
	return nil
}

func main() {
	conf,err := config.Read()
	if err != nil {
		fmt.Printf("%v\n", err)
	}
	var newConf state
	newConf.conf = &conf
	var newCommands commands
	newCommands.commands = make(map[string]func(*state, command) error)
	newCommands.commands["login"] = handlerLogin 
	if len(os.Args) < 2 {
		fmt.Printf("no args")
		os.Exit(1)
	}
	var newCommand command
	newCommand.name = os.Args[1]
	newCommand.args = os.Args[2:]
	err = newCommands.run(&newConf, newCommand)
	if err != nil {
			fmt.Printf("%v\n", err)
			os.Exit(1)
		}
}
