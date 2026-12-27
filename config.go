package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/tidwall/jsonc"
);

func LoadConfig(path string) (*Config, error) {
	if path == "" {
		return nil, fmt.Errorf("Configuration path is empty");
	}
	
	data, err := os.ReadFile(path);
	
	if err != nil {
		return nil, err;
	}
	
	cleanJSON := jsonc.ToJSON(data);
	
	var config Config;
	
	if err := json.Unmarshal(cleanJSON, &config); err != nil {
		return nil, err;
	}
	
	return &config, nil;
}