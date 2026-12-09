package main

import (
	"context"
	"os"

	"github.com/middleman1337/mystro-container/logging"
	"mythicTCP/tcpserver"
)

func main() {
	tcpserver.InitializeLocalConfig()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	for index, instance := range tcpserver.Config.Instances {
		logging.LogInfo("Initializing tcp peer service", "instance", index+1)
		manager := tcpserver.Initialize(instance)
		manager.Start(ctx)
		api := tcpserver.InitializeApi(manager)
		go func() {
			err := api.ListenAndServe()
			if err != nil {
				logging.LogError(err, "stopped serving the interface of the peers")
				os.Exit(1)
			}
		}()
	}
	forever := make(chan bool)
	<-forever
}
