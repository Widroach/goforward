package main

import (
	"fmt"
	"io"
	"log/slog"
	"net"
	"strconv"
	"sync"
	"time"
)

const RETRY_DURATION = time.Second * 3

func connectToTarget() {

	for {
		localService := dialLocalService()
		if localService == nil {
			slog.Error("could not connect to the target, retrying")
			time.Sleep(RETRY_DURATION)
			continue
		}

		remoteServer := dialRemoteServer()
		if remoteServer == nil {
			slog.Error("could not connect to the remote server, retrying")
			time.Sleep(RETRY_DURATION)
			continue

		}

		fmt.Printf("Connection is established with %s\n", remoteServer.RemoteAddr())
		transferData(localService, remoteServer)

		localService.Close()
		remoteServer.Close()
	}
}

func dialLocalService() net.Conn {
	localService, err := net.DialTimeout("tcp", net.JoinHostPort(targetAddress, strconv.Itoa(targetPort)), time.Minute*5)
	if err != nil {
		slog.Debug("could not connect to the target", "err", err)
		return nil
	}
	return localService
}

func dialRemoteServer() net.Conn {
	remoteServer, err := net.DialTimeout("tcp", net.JoinHostPort(remoteAddress, strconv.Itoa(remotePort)), time.Minute*5)
	if err != nil {
		slog.Debug("could not connect to the remote server", "err", err)
		return nil
	}
	return remoteServer
}

func handleCopy(dst, src net.Conn) {
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		io.Copy(src, dst)

		_ = src.(*net.TCPConn).CloseWrite()
	}()
	go func() {
		defer wg.Done()
		io.Copy(dst, src)
		_ = dst.(*net.TCPConn).CloseWrite()
	}()

	wg.Wait()
}
