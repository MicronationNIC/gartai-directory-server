#!/bin/bash
GOOS=windows GOARCH=amd64 go build -o out/gds_windows_amd64.exe .
GOOS=windows GOARCH=arm64 go build -o out/gds_windows_arm64.exe .
GOOS=windows GOARCH=386 go build -o out/gds_windows_386.exe .
GOOS=linux GOARCH=amd64 go build -o out/gds_linux_amd64 .
GOOS=linux GOARCH=arm64 go build -o out/gds_linux_arm64 .
GOOS=linux GOARCH=386 go build -o out/gds_linux_386 .