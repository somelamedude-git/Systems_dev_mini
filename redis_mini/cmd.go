package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type ClientData struct {
	client   string
	database *Database
}

type Command struct {
	com  string
	args []string
}

func encodeBulkString(s string, buf *bytes.Buffer) {
	buf.WriteString("$")
	buf.WriteString(strconv.Itoa(len(s)))
	buf.WriteString("\r\n")
	buf.WriteString(s)
	buf.WriteString("\r\n")
}

func EncodeCommand(cmd string) []byte {
	arr := strings.Fields(cmd)
	var buf bytes.Buffer

	buf.WriteString("*")
	buf.WriteString(strconv.Itoa(len(arr)))
	buf.WriteString("\r\n")

	for _, s := range arr {
		encodeBulkString(s, &buf)
	}

	return buf.Bytes()
}

func DecodeCommand(buf *bytes.Buffer) (Command, error) {
	reader := bufio.NewReader(buf)

	line, err := reader.ReadString('\n')
	if err != nil {
		return Command{}, err
	}

	if len(line) < 3 || line[0] != '*' || !strings.HasSuffix(line, "\r\n") {
		return Command{}, fmt.Errorf("invalid RESP array header")
	}

	count, err := strconv.Atoi(line[1 : len(line)-2])
	if err != nil || count < 1 {
		return Command{}, fmt.Errorf("invalid array length")
	}

	parts := make([]string, count)

	for i := 0; i < count; i++ {
		line, err = reader.ReadString('\n')
		if err != nil {
			return Command{}, err
		}

		if len(line) < 3 || line[0] != '$' || !strings.HasSuffix(line, "\r\n") {
			return Command{}, fmt.Errorf("invalid bulk string header")
		}

		length, err := strconv.Atoi(line[1 : len(line)-2])
		if err != nil || length < 0 {
			return Command{}, fmt.Errorf("invalid bulk string length")
		}

		data := make([]byte, length)
		if _, err := io.ReadFull(reader, data); err != nil {
			return Command{}, err
		}

		// Consume trailing CRLF.
		crlf := make([]byte, 2)
		if _, err := io.ReadFull(reader, crlf); err != nil {
			return Command{}, err
		}
		if string(crlf) != "\r\n" {
			return Command{}, fmt.Errorf("missing bulk string terminator")
		}

		parts[i] = string(data)
	}

	return Command{
		com:  strings.ToUpper(parts[0]),
		args: parts[1:],
	}, nil
}
