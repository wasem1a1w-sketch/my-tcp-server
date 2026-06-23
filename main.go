package main

import (
	"bytes"
	"fmt"
	"log"
	"net"
	"os"
	"strconv"
)

func main() {
	listener, err := net.Listen("tcp", ":8059")
	if err != nil {
		log.Fatalf("Failed to bind port: %v", err)
	}
	defer listener.Close()
	fmt.Println("Server listening on port 8059...")
	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Printf("Connection error: %v\n", err)
			continue

		}
		go handleClient(conn)
	}
}

func decodeUrlEncoded(src []byte) []byte {
	w := 0
	for r := 0; r < len(src); r++ {
		switch src[r] {
		case '+':
			src[w] = ' '
			w++
		case '%':
			if r+2 < len(src) {
				b, err := parseHexPair(src[r+1], src[r+2])
				if err == nil {
					src[w] = b
					w++
					r += 2
					continue
				}
			}
			src[w] = src[r]
			w++
		default:
			src[w] = src[r]
			w++
		}
	}
	return src[:w]
}

func parseHexPair(h1, h2 byte) (byte, error) {
	val1, err1 := hexnconvert(h1)
	val2, err2 := hexnconvert(h2)
	if err1 != nil || err2 != nil {
		return 0, fmt.Errorf("invalid hex sequence")
	}
	return (val1 << 4) | val2, nil
}

func hexnconvert(b byte) (byte, error) {
	switch {
	case b >= '0' && b <= '9':
		return b - '0', nil
	case b >= 'a' && b <= 'f':
		return b - 'a' + 10, nil
	case b >= 'A' && b <= 'F':
		return b - 'A' + 10, nil
	default:
		return 0, fmt.Errorf("not hex")
	}
}

func handleClient(conn net.Conn) {
	defer conn.Close()
	startLineBytes, err := readLine(conn)
	if err != nil {
	}
	fmt.Printf("Request Line: %s\n", startLineBytes)
	headers := make(map[string][]byte)
	for {
		lineBytes, err := readLine(conn)
		if err != nil || len(lineBytes) == 0 {
			break
		}

		parts := bytes.SplitN(lineBytes, []byte(":"), 2)
		if len(parts) == 2 {
			key := string(bytes.TrimSpace(parts[0]))
			val := bytes.TrimSpace(parts[1])
			headers[key] = val
		}
	}
	fields := bytes.Fields(startLineBytes)
	if len(fields) < 2 {
		return
	}
	method := fields[0]
	pathBytes := fields[1]
	switch {
	case bytes.Equal(method, []byte("POST")):
		if bytes.Equal(pathBytes, []byte("/submit-contact")) {
			lengthBytes := headers["Content-Length"]
			length, _ := strconv.Atoi(string(lengthBytes))
			bodyBuffer := make([]byte, length)
			_, err := conn.Read(bodyBuffer)
			if err != nil {
				return
			}
			decodedBody := decodeUrlEncoded(bodyBuffer)
			fmt.Printf("Form Data Received as []byte: %s\n", decodedBody)

			successHTML := "<h1>Thank you, message received!</h1><a href='/'>Go Back</a>"
			sendSimpleResponse(conn, "HTTP/1.1 200 OK", successHTML)
			return
		}
		sendSimpleResponse(conn, "HTTP/1.1 404 Not Found", "Not Found")
		return

	case bytes.Equal(method, []byte("GET")):
		fileNameBytes := []byte("index.html")

		if !bytes.Equal(pathBytes, []byte("/")) {
			fileNameBytes = bytes.TrimPrefix(pathBytes, []byte("/"))
		}
		fileBytes, err := os.ReadFile(string(fileNameBytes))
		if err != nil {
			if os.IsNotExist(err) {
				sendSimpleResponse(conn, "HTTP/1.1 404 Not Found", "<h1>404 Not Found</h1>")
			} else {
				sendSimpleResponse(conn, "HTTP/1.1 500 Internal Server Error", "Internal Error")
			}
			return
		}

		contentType := "application/octet-stream"
		switch {
		case bytes.HasSuffix(fileNameBytes, []byte(".html")):
			contentType = "text/html; charset=utf-8"
		case bytes.HasSuffix(fileNameBytes, []byte(".css")):
			contentType = "text/css; charset=utf-8"
		case bytes.HasSuffix(fileNameBytes, []byte(".js")):
			contentType = "application/javascript; charset=utf-8"
		case bytes.HasSuffix(fileNameBytes, []byte(".png")):
			contentType = "image/png"
		case bytes.HasSuffix(fileNameBytes, []byte(".jpg")), bytes.HasSuffix(fileNameBytes, []byte(".jpeg")):
			contentType = "image/jpeg"
		case bytes.HasSuffix(fileNameBytes, []byte(".svg")):
			contentType = "image/svg+html"
		}

		responseHeader := fmt.Sprintf(
			"HTTP/1.1 200 OK\r\nContent-Type: %s\r\nContent-Length: %d\r\nConnection: close\r\n\r\n",
			contentType, len(fileBytes),
		)
		conn.Write([]byte(responseHeader))
		conn.Write(fileBytes)

	default:
		sendSimpleResponse(conn, "HTTP/1.1 405 Method Not Allowed", "Method not allowed")
	}
}

func sendSimpleResponse(conn net.Conn, status string, body string) {
	resp := fmt.Sprintf("%s\r\nContent-Type: text/html\r\nContent-Length: %d\r\n\r\n%s", status, len(body), body)
	conn.Write([]byte(resp))
}

func readLine(conn net.Conn) ([]byte, error) {
	var lineBuffer []byte
	singleByte := make([]byte, 1)
	nextByte := make([]byte, 1)
	for {
		_, err := conn.Read(singleByte)
		if err != nil {
			return nil, err
		}
		b := singleByte[0]
		if b == '\r' {
			_, err := conn.Read(nextByte)
			if err != nil {
				return nil, err
			}
			if nextByte[0] == '\n' {
				return lineBuffer, nil
			}
			lineBuffer = append(lineBuffer, b, nextByte[0])
			continue
		}
		lineBuffer = append(lineBuffer, b)
	}
}
