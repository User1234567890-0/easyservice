package easyservice

import (
	"bufio"
	"fmt"
	"net"
	"strings"
)

// Service represents a simple local service.
type Service struct {
	Name      string
	Port      int
	handler   func(string) string
	isRunning bool
}

// NewService creates a new service.
func NewService(serviceName string, port int) *Service {
	return &Service{
		Name: serviceName,
		Port: port,
		handler: func(message string) string {
			return "Message received: " + message
		},
	}
}

// OnMessage sets the function that handles incoming messages.
func (service *Service) OnMessage(
	handler func(message string) string,
) {
	if handler != nil {
		service.handler = handler
	}
}

// Start starts listening for messages.
//
// Start blocks until the service stops or encounters an error.
func (service *Service) Start() error {
	if service.isRunning {
		return fmt.Errorf(
			"service %q is already running",
			service.Name,
		)
	}

	address := fmt.Sprintf("127.0.0.1:%d", service.Port)

	listener, err := net.Listen("tcp", address)
	if err != nil {
		return fmt.Errorf(
			"could not start service %q: %w",
			service.Name,
			err,
		)
	}
	defer listener.Close()

	service.isRunning = true
	defer func() {
		service.isRunning = false
	}()

	fmt.Printf(
		"%s is running on port %d\n",
		service.Name,
		service.Port,
	)

	for {
		connection, err := listener.Accept()
		if err != nil {
			return fmt.Errorf(
				"service %q could not accept connection: %w",
				service.Name,
				err,
			)
		}

		go service.handleConnection(connection)
	}
}

func (service *Service) handleConnection(connection net.Conn) {
	defer connection.Close()

	reader := bufio.NewReader(connection)

	message, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Message reading error:", err)
		return
	}

	message = strings.TrimSpace(message)
	reply := service.handler(message)

	_, err = fmt.Fprintln(connection, reply)
	if err != nil {
		fmt.Println("Reply sending error:", err)
	}
}