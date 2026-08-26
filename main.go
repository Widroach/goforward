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
	targetAddress string
	targetPort    int
)

func main() {
	serverFlags, clientFlags := initFlags()
	switch os.Args[1] {
	case "server":
		serverFlags.Parse(os.Args[2:])
		startListener()
	case "client":
		clientFlags.Parse(os.Args[2:])
		connectToTarget()
	default:
		os.Exit(1)
	}
}

func initFlags() (*flag.FlagSet, *flag.FlagSet) {
	serverFlags := flag.NewFlagSet("server", flag.ExitOnError)
	serverFlags.StringVar(&localAddress, "interface", "0.0.0.0", "local ip address (--address <ipv4/ipv6>)")
	serverFlags.StringVar(&localAddress, "i", "0.0.0.0", "local ip address")
	serverFlags.IntVar(&localPort, "port", 1338, "local port, default is 1338 (--port <port>)")
	serverFlags.IntVar(&localPort, "p", 1338, "local port, default is 1338 (-p <port>)")

	clientFlags := flag.NewFlagSet("client", flag.ExitOnError)
	clientFlags.StringVar(&remoteAddress, "interface", "", "remote ip address (--address <ipv4/ipv6>)")
	clientFlags.StringVar(&remoteAddress, "i", "", "remote ip address (--address <ipv4/ipv6>)")
	clientFlags.IntVar(&remotePort, "port", 1338, "remote port, default is 1338 (--port <port>)")
	clientFlags.IntVar(&remotePort, "p", 1338, "remote port, default is 1338 (-p <port>)")
	clientFlags.StringVar(&targetAddress, "target", "127.0.0.1", "internal service address to forward")
	clientFlags.IntVar(&targetPort, "tp", 80, "internal target port (-tp <port>)")

	return serverFlags, clientFlags
}
