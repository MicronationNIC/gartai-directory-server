package main

import "flag"

func ParseArguments() Arguments {
	configpath := flag.String("config", "/etc/gds/conf.jsonc", "Path to configuration file");
	port := flag.Int64("port", -1, "Path to configuration file");

	flag.Parse();
	
	var portUInt16 *uint16 = nil;
	
	if *port >= 0 && *port <= 65535 {
		v := uint16(*port);
		portUInt16 = &v;
	}
	
	retval := Arguments{
		configpath: *configpath,
		port: portUInt16,
	}

	return retval;
}
