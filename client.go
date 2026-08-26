package main

import (
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"strconv"
	"time"
)

func connectToTarget() {
	localService := dialLocalService()
	remoteServer := dialRemoteServer()
	fmt.Printf("Connection is established with %s", remoteServer.RemoteAddr().String())
	defer localService.Close()
	defer remoteServer.Close()

	handleCopy(localService, remoteServer)
}

func dialLocalService() net.Conn {
	localService, err := net.DialTimeout("tcp", net.JoinHostPort(targetAddress, strconv.Itoa(targetPort)), time.Minute*5)
	if err != nil {
		slog.Error("could not connect to the target", "err", err)
		os.Exit(1)
	}
	return localService
}

func dialRemoteServer() net.Conn {
	remoteServer, err := net.DialTimeout("tcp", net.JoinHostPort(remoteAddress, strconv.Itoa(remotePort)), time.Minute*5)
	if err != nil {
		slog.Error("could not connect to the target", "err", err)
		os.Exit(1)
	}
	return remoteServer
}

func handleCopy(dst, src net.Conn) {
	go io.Copy(src, dst)
	io.Copy(dst, src)
}
