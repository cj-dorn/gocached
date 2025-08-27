package main

import (
	"flag"
	"log"
	"memcached/server"
	"time"
)

var serverIP *string = flag.String("ip", "127.0.0.1", "server address")
var serverPort *int = flag.Int("port", 11211, "server port")

func main() {

	server, err := server.NewServer(*serverIP, uint16(*serverPort), 150, time.Hour*5)
	if err != nil {
		log.Fatal(err)
	}

	err = server.Start()
	if err != nil {
		log.Fatal(err)
	}
	// /time.Sleep(3 * time		.Second)

}
