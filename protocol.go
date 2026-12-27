package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"os"
);

type Request struct {
	Version uint32
	Action string
	Query []byte
}

type Response struct {
	Status uint16
	Data []byte
}

func ReadRequest(conn net.Conn) (*Request, error) {
	header := make([]byte, 9);
	if _, err := io.ReadFull(conn, header); err != nil {
		return nil, err;
	}
	
	version := binary.BigEndian.Uint32(header[0:4]);
	actionLen := int(header[4]);
	queryLen := binary.BigEndian.Uint32(header[5:9]);
	
	if version != 0 {
		return nil, fmt.Errorf("Unsupported protocol version: %d", version);
	}
	
	if actionLen == 0 {
		return nil, fmt.Errorf("Empty action");
	}
	
	if queryLen > 16*1024*1024 {
        return nil, fmt.Errorf("query too large");
    }
	
	action := make([]byte, actionLen);
	
	if _, err := io.ReadFull(conn, action); err != nil {
		return nil, err;
	}
	
	query := make([]byte, queryLen);
	
	if _, err := io.ReadFull(conn, query); err != nil {
		return nil, err;
	}
	
	return &Request{
		Version: version,
		Action: string(action),
		Query: query,
	}, nil;
}

func WriteResponse(conn net.Conn, response *Response) error {
	header := make([]byte, 6);
	binary.BigEndian.PutUint16(header[0:2], response.Status);
	binary.BigEndian.PutUint32(header[2:6], uint32(len(response.Data)));
	if err := writeAll(conn, header); err != nil {
		return err;
	}
	
	if err := writeAll(conn, response.Data); err != nil {
		return err;
	}
	
	return nil;
}

func writeAll(conn net.Conn, data []byte) error {
	for len(data) > 0 {
		n, err := conn.Write(data);
		if err != nil {
			return err;
		}
		
		if n == 0 {
			return io.ErrShortWrite;
		}
		
		data = data[n:];
	}
	
	return nil;
}

func HandleRequest(request *Request) (*Response, error) {
	switch request.Action {
	case "GETDIR":
		return HandleGetDir(request);
	default:
		return HandleDefault(request);
	}
}

func HandleGetDir(request *Request) (*Response, error) {
	data, err := os.ReadFile(DirectoryFilePath);
	
	data = minifyJSONC(data)
	
	if err != nil {
		return nil, err;
	}
	
	return &Response{
		Status: 0x1000,
		Data: data,
	}, nil;
}

func HandleDefault(request *Request) (*Response, error) {
	return &Response{
		Status: 0x2002,
		Data: nil,
	}, nil;
}