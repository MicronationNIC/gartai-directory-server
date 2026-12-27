package main

import (
	"flag"
	"fmt"
	"os"
)

type TlsConfig struct {
	Port uint16
	FullchainPath string
	PrivKeyPath string
}

type Config struct {
	GtDir string `json:"gtdir"`
	Tls struct {
		Port *uint16 `json:"port"`
		FullchainPath string `json:"fullchain"`
		PrivKeyPath string `json:"privkey"`
	} `json:"tls"`
}

type Arguments struct {
	configpath string
	port *uint16
}

var DirectoryFilePath string;

func main() {
	args := ParseArguments();
	var port uint16 = 3994;

	if args.configpath == "" {
		fmt.Println("Configuration directory invalid");
		flag.Usage();
		return;
	}
	
	config, err := LoadConfig(args.configpath);
	
	if err != nil { fmt.Println(err); os.Exit(1) }
	
	if args.port == nil && config.Tls.Port != nil {
		port = *config.Tls.Port;
	} else if args.port != nil {
		port = *args.port;
	}
	
	fmt.Println("Config file", args.configpath);
	fmt.Println("Port", port);
	fmt.Println("Gartai Directory File", config.GtDir);
	
	DirectoryFilePath = config.GtDir;
	
	if err := StartServer(TlsConfig{
		Port: port,
		FullchainPath: config.Tls.FullchainPath,
		PrivKeyPath: config.Tls.PrivKeyPath,
	}); err != nil {
		fmt.Println("Server error:", err);
		os.Exit(1);
	}
}