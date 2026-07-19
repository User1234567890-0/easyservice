package easyservice

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"time"
)

// Send sends a message to a service running on localhost.
func Send(port int, message string) (string, error) {
	address := fmt.Sprintf("127.0.0.1:%d", port)

	connection, err := net.DialTimeout(
		"tcp",
		address,
		5*time.Second,
	)
	if err != nil {
		return "", fmt.Errorf(
			"could not connect to service on port %d: %w",
			port,
			err,
		)
	}
	defer connection.Close()

	_, err = fmt.Fprintln(connection, message)
	if err != nil {
		return "", fmt.Errorf(
			"could not send message: %w",
			err,
		)
	}

	reader := bufio.NewReader(connection)

	reply, err := reader.ReadString('\n')
	if err != nil {
		return "", fmt.Errorf(
			"could not read service reply: %w",
			err,
		)
	}

	return strings.TrimSpace(reply), nil
}