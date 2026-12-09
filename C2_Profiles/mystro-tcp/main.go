package main

import (
	tcpfunctions "MyContainer/mystro-tcp/c2functions"
	"github.com/middleman1337/mystro-container"
)

func main() {
	// load up the agent functions directory so all the init() functions execute
	tcpfunctions.Initialize()
	// sync over definitions and listen
	MythicContainer.StartAndRunForever([]MythicContainer.MythicServices{
		MythicContainer.MythicServiceC2,
	})
}
