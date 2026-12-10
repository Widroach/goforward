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
	addr := net.JoinHostPort(remoteAddress, strconv.Itoa(remotePort))
	for {
		remoteConn, err := net.DialTimeout("tcp", addr, time.Second*5)
		if err != nil {
			slog.Error("could not connect to remote server, retrying", "err", err)
			time.Sleep(RETRY_DURATION)
			continue
		}
		defer remoteConn.Close()

		session, err := yamux.Server(remoteConn, nil)
		if err != nil {
			slog.Error("failed to create yamux session", "err", err)
			time.Sleep(RETRY_DURATION)
			continue
		}
		defer session.Close()
		fmt.Printf("Connected to server %s\n", remoteConn.RemoteAddr())

		for {
			stream, err := session.Accept()
			if err != nil {
				slog.Error("yamux session closed, reconnecting", "err", err)
				break
			}
			go handleStream(stream)
		}
	}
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
