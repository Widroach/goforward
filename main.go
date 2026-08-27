package main

import (
	"flag"
	"fmt"
	"os"
)

var (
	remoteAddress string
	remotePort    int
	localAddress  string
	localPort     int
	targetAddress string = "127.0.0.1"
	targetPort    int
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: goforward <server|client> [flags]")
		os.Exit(2)
	}

	serverFlags, clientFlags := initFlags()
	switch os.Args[1] {
	case "server":
		if err := serverFlags.Parse(os.Args[2:]); err != nil {
			if err == flag.ErrHelp {
				os.Exit(0)
			}
			serverFlags.Usage()
			os.Exit(2)
		}
		if localPort <= 0 {
			fmt.Fprintln(os.Stderr, "error: -port must be greater than 0")
			serverFlags.Usage()
			os.Exit(2)
		}
		startListener()
	case "client":
		if err := clientFlags.Parse(os.Args[2:]); err != nil {
			if err == flag.ErrHelp {
				os.Exit(0)
			}
			clientFlags.Usage()
			os.Exit(2)
		}
		if remoteAddress == "" {
			fmt.Fprintln(os.Stderr, "error: remote -interface/-i is required")
			clientFlags.Usage()
			os.Exit(2)
		}
		if remotePort <= 0 || targetPort <= 0 {
			fmt.Fprintln(os.Stderr, "error: -port and -tp must be greater than 0")
			clientFlags.Usage()
			os.Exit(2)
		}
		connectToTarget()
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n", os.Args[1])
		fmt.Fprintln(os.Stderr, "usage: goforward <server|client> [flags]")
		os.Exit(2)
	}
}

func initFlags() (*flag.FlagSet, *flag.FlagSet) {
	serverFlags := flag.NewFlagSet("server", flag.ContinueOnError)
	serverFlags.StringVar(&localAddress, "lhost", "0.0.0.0", "local ip address (--address <ipv4/ipv6>)")
	serverFlags.IntVar(&localPort, "port", 1338, "local port, default is 1338 (--port <port>)")
	serverFlags.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: goforward server [flags]")
		serverFlags.PrintDefaults()
	}

	clientFlags := flag.NewFlagSet("client", flag.ContinueOnError)
	clientFlags.StringVar(&remoteAddress, "rhost", "", "remote ip address (--address <ipv4/ipv6>)")
	clientFlags.IntVar(&remotePort, "port", 1338, "remote port, default is 1338 (--port <port>)")
	clientFlags.IntVar(&targetPort, "tp", 80, "port to forward (-tp <port>)")
	clientFlags.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: goforward client [flags]")
		clientFlags.PrintDefaults()
	}

	return serverFlags, clientFlags
}
