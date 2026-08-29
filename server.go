package main

import (
	"fmt"
	"log/slog"
	"net"
	"os"
	"strconv"

	"github.com/hashicorp/yamux"
)

func startListener() {
	localListener, err := net.Listen("tcp", net.JoinHostPort("0.0.0.0", strconv.Itoa(remotePort)))
	if err != nil {
		slog.Error("error starting the local listener", "err", err)
		os.Exit(1)
	}
	fmt.Printf("Forwarded service will be available on \"0.0.0.0:9999\"\n")

	remoteListener, err := net.Listen("tcp", net.JoinHostPort(localAddress, strconv.Itoa(localPort)))
	if err != nil {
		slog.Error("error starting the remote listener", "err", err)
		os.Exit(1)
	}
	fmt.Printf("Waiting for incoming remote client connection on: %s\n", net.JoinHostPort(localAddress, strconv.Itoa(localPort)))

	for {
		remoteClient, err := remoteListener.Accept()
		if err != nil {
			slog.Error("error establishing connection with remote client", "err", err)
			continue
		}
		fmt.Printf("Connection is established with %s\n", remoteClient.RemoteAddr())
		go handleRemoteClient(remoteClient, localListener)
	}
}

func handleRemoteClient(remoteClient net.Conn, localListener net.Listener) {
	session, err := yamux.Client(remoteClient, nil)
	if err != nil {
		slog.Error("failed to create yamux session", "err", err)
		remoteClient.Close()
		return
	}
	defer session.Close()

	for {
		localClient, err := localListener.Accept()
		if err != nil {
			slog.Error("error accepting local client", "err", err)
			continue
		}

		go func(lc net.Conn) {
			defer lc.Close()

			stream, err := session.Open()
			if err != nil {
				slog.Error("failed to open yamux stream", "err", err)
				return
			}
			defer stream.Close()
			transferData(stream, lc)
		}(localClient)
	}
}
