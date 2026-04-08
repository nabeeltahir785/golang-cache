package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"strings"

	"github.com/muhammadnabeelmehmood/redis-clone-golang/internal/protocol"
)

func main() {
	host := flag.String("host", "localhost", "Server hostname")
	port := flag.Int("port", 6379, "Server port")
	flag.Parse()

	address := fmt.Sprintf("%s:%d", *host, *port)
	conn, err := net.Dial("tcp", address)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: could not connect to %s: %v\n", address, err)
		os.Exit(1)
	}
	defer conn.Close()

	fmt.Printf("Connected to %s\n", address)
	fmt.Println("Type 'quit' or 'exit' to disconnect.")

	reader := protocol.NewReader(conn)
	writer := protocol.NewWriter(conn)
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Printf("%s> ", address)
		if !scanner.Scan() {
			break
		}

		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}

		if strings.ToLower(input) == "exit" || strings.ToLower(input) == "quit" {
			sendCommand(writer, []string{"QUIT"})
			fmt.Println("Bye!")
			return
		}

		tokens := parseInput(input)
		if len(tokens) == 0 {
			continue
		}

		if err := sendCommand(writer, tokens); err != nil {
			fmt.Fprintf(os.Stderr, "Error sending command: %v\n", err)
			return
		}

		response, err := reader.ReadCommand()
		if err != nil {
			if err == io.EOF {
				fmt.Println("Server closed connection.")
				return
			}
			fmt.Fprintf(os.Stderr, "Error reading response: %v\n", err)
			return
		}

		displayResponse(response, "")
	}
}

func sendCommand(writer *protocol.Writer, args []string) error {
	elements := make([]*protocol.RESPValue, 0, len(args))
	for _, arg := range args {
		elements = append(elements, protocol.NewBulkString(arg))
	}

	if err := writer.WriteValue(protocol.NewArray(elements)); err != nil {
		return err
	}
	return writer.Flush()
}

func displayResponse(value *protocol.RESPValue, indent string) {
	if value == nil {
		fmt.Println(indent + "(nil)")
		return
	}

	switch value.Type {
	case protocol.SimpleString:
		fmt.Printf("%s\"%s\"\n", indent, value.Str)

	case protocol.Error:
		fmt.Printf("%s(error) %s\n", indent, value.Str)

	case protocol.Integer:
		fmt.Printf("%s(integer) %d\n", indent, value.Num)

	case protocol.BulkString:
		if value.IsNull {
			fmt.Println(indent + "(nil)")
		} else {
			fmt.Printf("%s\"%s\"\n", indent, value.Str)
		}

	case protocol.Array:
		if value.IsNull || len(value.Array) == 0 {
			fmt.Println(indent + "(empty array)")
			return
		}

		for i, element := range value.Array {
			fmt.Printf("%s%d) ", indent, i+1)
			displayResponseInline(element)
		}
	}
}

func displayResponseInline(value *protocol.RESPValue) {
	if value == nil {
		fmt.Println("(nil)")
		return
	}

	switch value.Type {
	case protocol.SimpleString:
		fmt.Printf("\"%s\"\n", value.Str)
	case protocol.Error:
		fmt.Printf("(error) %s\n", value.Str)
	case protocol.Integer:
		fmt.Printf("(integer) %d\n", value.Num)
	case protocol.BulkString:
		if value.IsNull {
			fmt.Println("(nil)")
		} else {
			fmt.Printf("\"%s\"\n", value.Str)
		}
	case protocol.Array:
		fmt.Println("(nested array)")
	}
}

func parseInput(input string) []string {
	var tokens []string
	var currentToken strings.Builder
	inQuote := false
	quoteChar := byte(0)

	for i := 0; i < len(input); i++ {
		ch := input[i]

		if inQuote {
			if ch == quoteChar {
				inQuote = false
				tokens = append(tokens, currentToken.String())
				currentToken.Reset()
			} else {
				currentToken.WriteByte(ch)
			}
		} else if ch == '"' || ch == '\'' {
			inQuote = true
			quoteChar = ch
		} else if ch == ' ' || ch == '\t' {
			if currentToken.Len() > 0 {
				tokens = append(tokens, currentToken.String())
				currentToken.Reset()
			}
		} else {
			currentToken.WriteByte(ch)
		}
	}

	if currentToken.Len() > 0 {
		tokens = append(tokens, currentToken.String())
	}

	return tokens
}
