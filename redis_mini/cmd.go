package main

import (
	"bytes"
	"strconv"
	"strings"
)

type ClientData struct{
	client string
	database *Database
}

func encodeBulkString(s string, buf bytes.Buffer) {
	buf.WriteString("$")
	buf.WriteString(strconv.Itoa(len(s)))

	buf.WriteString("\r\n")
	buf.WriteString(s)
	buf.WriteString("\r\n")
}

func EncodeCommand(cmd string) []byte {
	arr := strings.Split(cmd, " ")
	var buf bytes.Buffer

	commandLen := len(arr)
	buf.WriteString("*")
	buf.WriteString(strconv.Itoa(commandLen))
	buf.WriteString("\r\n")

	for _, s := range arr {
		encodeBulkString(s, buf)
	}

	return buf.Bytes()
}

