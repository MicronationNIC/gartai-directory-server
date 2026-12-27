package main

import (
	"crypto/tls"
	"fmt"
	"net"
)

func StartServer(tlsConfig TlsConfig) error {
	cert, err := tls.LoadX509KeyPair(
		tlsConfig.FullchainPath,
		tlsConfig.PrivKeyPath,
	)
	if err != nil { return err; }
	
	tlsCfg := &tls.Config{
		Certificates: []tls.Certificate{cert},
		MinVersion: tls.VersionTLS13,
	}
	
	listener, err := tls.Listen(
		"tcp",
		fmt.Sprintf(":%d", tlsConfig.Port),
		tlsCfg,
	);
	
	if err != nil { return err; }
	
	defer listener.Close();
	
	fmt.Printf("Gartai Directory Server listening on port %d\n", tlsConfig.Port);
	
	for {
		conn, err := listener.Accept();
		if err != nil {
			return err;
		}
		go HandleConnection(conn)
	}
}

func HandleConnection(conn net.Conn) {
	defer conn.Close()
	
	request, err := ReadRequest(conn);
	if err != nil {
		fmt.Println("Connection Error:", err);
		return;
	}
	
	response, err := HandleRequest(request);
	if err != nil {
		fmt.Println("Request error:", err);
		return;
	}
	
	if err := WriteResponse(conn, response); err != nil {
		fmt.Println("Write error:", err);
		return;
	}
}