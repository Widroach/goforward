package main

import (
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
)

func startListener() {
	listener, err := net.Listen("tcp", fmt.Sprintf("%s:%d", localAddress, localPort))
	if err != nil {
		slog.Error("error starting the listener", "err", err, "address", fmt.Sprintf("%s%d", localAddress, localPort))
		os.Exit(1)
	}
	fmt.Printf("Listening incoming connection on %s:%d\n", localAddress, localPort)
	remoteClient, err := listener.Accept()
	if err != nil {
		slog.Error("error establishing connection with the client", "err", err, "client_address", remoteClient.RemoteAddr())
		os.Exit(1)
	}
	defer remoteClient.Close()
	fmt.Printf("Client connected: %s\n", remoteClient.RemoteAddr())

	localClient, err := listener.Accept()
	if err != nil {
		slog.Error("error establishing connection with the client", "err", err, "client_address", remoteClient.RemoteAddr())
		os.Exit(1)
	}
	defer localClient.Close()

	go io.Copy(localClient, remoteClient)
	io.Copy(remoteClient, localClient)
}
