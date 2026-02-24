package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
)

const version = "1.0.0"

func main() {
	showVersion := flag.Bool("version", false, "Show version and exit")
	v6Addr := flag.String("v6-addr", "[::]", "IPv6 listen address")
	v6Port := flag.Int("v6-port", 8080, "IPv6 listen port")
	v4Addr := flag.String("v4-addr", "127.0.0.1", "IPv4 target address")
	v4Port := flag.Int("v4-port", 80, "IPv4 target port")
	flag.Parse()

	if *showVersion {
		fmt.Printf("d4n6 - IPv6 to IPv4 Port Forwarder v%s\n", version)
		os.Exit(0)
	}

	if *v6Port <= 0 || *v6Port > 65535 || *v4Port <= 0 || *v4Port > 65535 {
		log.Fatal("Invalid port number")
	}

	v6Listen := fmt.Sprintf("%s:%d", *v6Addr, *v6Port)
	v4Target := fmt.Sprintf("%s:%d", *v4Addr, *v4Port)

	log.Printf("Starting d4n6 v%s", version)
	log.Printf("Listening on IPv6: %s", v6Listen)
	log.Printf("Forwarding to IPv4: %s", v4Target)

	listener, err := net.Listen("tcp6", v6Listen)
	if err != nil {
		log.Fatalf("Failed to listen on %s: %v", v6Listen, err)
	}
	defer listener.Close()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Println("Shutting down...")
		listener.Close()
		os.Exit(0)
	}()

	for {
		clientConn, err := listener.Accept()
		if err != nil {
			select {
			case <-sigChan:
				return
			default:
				log.Printf("Accept error: %v", err)
				continue
			}
		}

		clientAddr := clientConn.RemoteAddr().String()
		log.Printf("New connection from %s", clientAddr)

		go handleConnection(clientConn, v4Target, clientAddr)
	}
}

func handleConnection(clientConn net.Conn, v4Target, clientAddr string) {
	defer clientConn.Close()

	targetConn, err := net.Dial("tcp4", v4Target)
	if err != nil {
		log.Printf("[%s] Failed to connect to %s: %v", clientAddr, v4Target, err)
		return
	}
	defer targetConn.Close()

	log.Printf("[%s] Connected to %s", clientAddr, v4Target)

	done := make(chan struct{})

	go func() {
		defer close(done)
		n, err := io.Copy(targetConn, clientConn)
		if err != nil {
			log.Printf("[%s] Error copying to target: %v", clientAddr, err)
		}
		log.Printf("[%s] Sent %d bytes to target", clientAddr, n)
	}()

	n, err := io.Copy(clientConn, targetConn)
	if err != nil {
		log.Printf("[%s] Error copying to client: %v", clientAddr, err)
	}
	log.Printf("[%s] Sent %d bytes to client", clientAddr, n)

	<-done
	log.Printf("[%s] Connection closed", clientAddr)
}
