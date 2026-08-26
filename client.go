package main

import (
	"fmt"
	"log/slog"
	"net"
	"strconv"
	"time"

	"github.com/hashicorp/yamux"
)

const RETRY_DURATION = time.Second * 3

func connectToTarget() {
	for {
		remoteConn, err := net.DialTimeout("tcp", net.JoinHostPort(remoteAddress, strconv.Itoa(remotePort)), time.Minute*5)
		if err != nil {
			slog.Error("could not connect to remote server, retrying", "err", err)
			time.Sleep(RETRY_DURATION)
			continue
		}
		session, err := yamux.Server(remoteConn, nil)
		if err != nil {
			slog.Error("failed to create yamux session", "err", err)
			remoteConn.Close()
			time.Sleep(RETRY_DURATION)
			continue
		}
		fmt.Printf("Connected to server %s\n", remoteConn.RemoteAddr())

		for {
			stream, err := session.Accept()
			if err != nil {
				slog.Error("yamux session closed, reconnecting", "err", err)
				break
			}
			go handleStream(stream)
		}
		session.Close()
		remoteConn.Close()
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

func handleStream(stream net.Conn) {
	defer stream.Close()
	target, err := net.DialTimeout("tcp", net.JoinHostPort(targetAddress, strconv.Itoa(targetPort)), time.Minute*5)
	if err != nil {
		slog.Error("could not connect to target", "err", err)
		return
	}
	defer target.Close()
	transferData(stream, target)
}
