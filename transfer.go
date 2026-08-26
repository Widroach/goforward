package main

import (
	"io"
	"log/slog"
	"net"
	"sync"
)

func transferData(dst, src net.Conn) {
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		io.Copy(src, dst)
		if err := src.(*net.TCPConn).CloseWrite(); err != nil {
			slog.Error("error closing the write operation", "err", err)
			return
		}
	}()

	go func() {
		defer wg.Done()
		io.Copy(dst, src)
		if err := dst.(*net.TCPConn).CloseWrite(); err != nil {
			slog.Error("error closing the write operation", "err", err)
			return
		}
	}()

	wg.Wait()
}
