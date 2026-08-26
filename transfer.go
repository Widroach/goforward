package main

import (
	"fmt"
	"io"
	"net"
	"sync"
)

func transferData(dst, src net.Conn) {
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		bytes, _ := io.Copy(src, dst)
		fmt.Printf("Transferring %d bytes to remote\n", bytes)
		src.Close()
	}()
	go func() {
		defer wg.Done()
		bytes, _ := io.Copy(dst, src)
		fmt.Printf("Received %d bytes from remote\n", bytes)
		dst.Close()
	}()
	wg.Wait()
	dst.Close()
	src.Close()
}
