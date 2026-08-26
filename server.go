package main

import (
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"strconv"
)

func startListener() {
	localListener, err := net.Listen("tcp", net.JoinHostPort("0.0.0.0", "9999"))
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
			os.Exit(1)
		}
		fmt.Printf("Connection is established with %s\n", remoteClient.RemoteAddr())
		go handleRemoteClient(remoteClient, localListener)
	}
}

func handleRemoteClient(remoteClient net.Conn, localListener net.Listener) {
	localClient, err := localListener.Accept()
	if err != nil {
		slog.Error("error establishing connection with remote client", "err", err)
		os.Exit(1)
	}
	defer remoteClient.Close()
	defer localClient.Close()

	go io.Copy(localClient, remoteClient)
	io.Copy(remoteClient, localClient)
}
