package main

import (
	"fmt"
	"io"
	"log/slog"
	"net"
	"sync"
)

func transferData(dst, src net.Conn) {
	defer src.Close()
	defer dst.Close()

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		bytes, err := io.Copy(src, dst)
		if err != nil {
			slog.Error("error transferring data", "err", err)
			return
		}
		fmt.Printf("Transferring %d bytes to %s\n", bytes, src.RemoteAddr()) // FIXME
		if err := closeWrite(src); err != nil {
			slog.Error("failed to close the stream", "err", err)
		}
	}()
	go func() {
		defer wg.Done()
		bytes, err := io.Copy(dst, src)
		if err != nil {
			slog.Error("error transferring data", "err", err)
			return
		}
		fmt.Printf("Received %d bytes from %s\n", bytes, dst.RemoteAddr()) // FIXME
		if err := closeWrite(dst); err != nil {
			slog.Error("failed to close the stream", "err", err)
		}
	}()

	wg.Wait()
}

func closeWrite(c net.Conn) error {
	if cw, ok := c.(*net.TCPConn); ok {
		if err := cw.CloseWrite(); err != nil {
			return err
		}
	} else {
		c.Close()
	}
	return nil
}
