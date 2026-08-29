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
			fmt.Fprintln(os.Stderr, "error: -p must be greater than 0")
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
			fmt.Fprintln(os.Stderr, "error: remote -i is required")
			clientFlags.Usage()
			os.Exit(2)
		}
		if remotePort <= 0 || targetPort <= 0 {
			fmt.Fprintln(os.Stderr, "error: -p and -t must be greater than 0")
			clientFlags.Usage()
			os.Exit(2)
		}
		connectToTarget()
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n", os.Args[1])
		fmt.Fprintln(os.Stderr, "usage: goforward <server|client> [flags]")
		fmt.Fprintln(os.Stderr, "example: goforward server -p 1338")
		fmt.Fprintln(os.Stderr, "example: goforward client -i 192.0.0.1 -p 1338 -t 80")
		os.Exit(2)
	}
}

func initFlags() (*flag.FlagSet, *flag.FlagSet) {
	serverFlags := flag.NewFlagSet("server", flag.ContinueOnError)
	serverFlags.StringVar(&localAddress, "i", "0.0.0.0", "local ip address to listen on (eg.: -i 0.0.0.0 )")
	serverFlags.IntVar(&localPort, "p", 1338, "local port to listen on (eg.: -p 1338")
	serverFlags.IntVar(&targetPort, "t", 9999, "external target port to make the forwarded service available on (eg.: -t 9999)")
	serverFlags.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: goforward server [flags] ")
		serverFlags.PrintDefaults()
	}

	clientFlags := flag.NewFlagSet("client", flag.ContinueOnError)
	clientFlags.StringVar(&remoteAddress, "i", "", "remote host to connect (-i <ipv4/ipv6>)")
	clientFlags.IntVar(&remotePort, "p", 1338, "port of the remote address (-p <port>)")
	clientFlags.IntVar(&targetPort, "t", 80, "target port to forward (-t <port>)")
	clientFlags.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: goforward client -h <host IP address> -t 80 ")
		clientFlags.PrintDefaults()
	}

	return serverFlags, clientFlags
}
