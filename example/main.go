package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/newton-miku/goping"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: goping <host> [options]")
		return
	}
	count := flag.Int("c", 4, "count")
	flag.Parse()
	for range *count {
	resp, err := goping.SingelPing(os.Args[1])
	if err != nil {
		switch err {
		case goping.ErrTimeout:
			fmt.Println("Ping", os.Args[1], "timeout")
		default:
			fmt.Println(err)
		}
	} else {
		fmt.Println("Ping", os.Args[1], ",Recived", resp.RespSize, "size packet from", resp.RespIP.To4(), "time=", resp.CostTime, "ms,TTL=", resp.TTL)
	}
	}
}
