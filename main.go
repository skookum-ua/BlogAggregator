package main

import (
	"fmt"
	"github.com/skookum-ua/BlogAggregator/internal/config"
)

func main() {
	conf,err := config.Read()
	if err != nil {
		fmt.Printf("%v\n", err)
	}
	fmt.Printf("%s\n",conf.Username)
	err = conf.SetUser("Pavlo")
	if err != nil {
		fmt.Printf("%v\n", err)
	}
	conf,err = config.Read()
	if err != nil {
		fmt.Printf("%v\n", err)
	}
	fmt.Printf("%s\n",conf.Username)
	fmt.Printf("%s\n",conf.Url)

}
