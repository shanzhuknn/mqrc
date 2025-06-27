package main

import (
	_ "mqrc/remote/config"
	"mqrc/remote/service"
)

func main() {

	//println("config:", config.Conf.Customer.Guid+"subB")

	service.SInit()

	select {}

}
