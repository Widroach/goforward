package main

import (
	"flag"
	"os"
)

var (
	remoteAddress string
	remotePort    int
	localAddress  string
	localPort     int
	targetPort    int
)

func main() {
	initFlags()
	switch os.Args[1] {
	case "server":
		startListener()
	case "client":
		connectToTarget()
	default:
		os.Exit(1)
	}

}

func initFlags() {
	serverFlags := flag.NewFlagSet("server", flag.ExitOnError)
	serverFlags.StringVar(&localAddress, "interface", "0.0.0.0", "local ip address (--address <ipv4/ipv6>)")
	serverFlags.StringVar(&localAddress, "i", "0.0.0.0", "local ip address")
	serverFlags.IntVar(&localPort, "port", 1338, "local port, default is 1338 (--port <port>)")
	serverFlags.IntVar(&localPort, "p", 1338, "local port, default is 1338 (-p <port>)")

	clientFlags := flag.NewFlagSet("client", flag.ExitOnError)
	clientFlags.StringVar(&remoteAddress, "interface", "", "remote ip address (--address <ipv4/ipv6>)")
	clientFlags.StringVar(&remoteAddress, "i", "", "remote ip address (--address <ipv4/ipv6>)")
	clientFlags.IntVar(&remotePort, "port", 1338, "remote port, default is 1337 (--port <port>)")
	clientFlags.IntVar(&remotePort, "p", 1338, "remote port, default is 1337 (-p <port>)")
	clientFlags.IntVar(&targetPort, "target", 8885, "local port to forward to remote server (-t <port>)")
	clientFlags.IntVar(&targetPort, "t", 8885, "local port to forward to remote server (-t <port>)")

	serverFlags.Parse(os.Args[2:])
	clientFlags.Parse(os.Args[2:])
}
