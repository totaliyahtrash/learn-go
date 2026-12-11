package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const (
	ServiceName = "test-config "
	DefaultPort = 8080
	MaxRetries  = 10
	MinPort     = 1
	MaxPort     = 65535
)

func parsePort(s string) (int, error) {
	result, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("invalid port %q: %w", s, err)
	}
	if result < MinPort || result > MaxPort {
		return 0, fmt.Errorf("port %d out of range (%d-%d)", result, MinPort, MaxPort)
	}
	return result, nil
}

func validate(host string, port int) (ok bool, err error) {
	if host == "" {
		return false, errors.New("host is empty")
	}
	if strings.ContainsAny(host, " \t\n") {
		return false, fmt.Errorf("host %q contains blank/empty space", host)
	}
	if port < MinPort || port > MaxPort {
		return false, fmt.Errorf("port %d out of range (%d-%d)", port, MinPort, MaxPort)
	}
	return true, nil
}

func main() {

	if len(os.Args) < 2 {
		fmt.Println("pls write something like go run main.go hello")
		os.Exit(1)
	}

	host := os.Args[1]
	port := DefaultPort

	if len(os.Args) >= 3 {
		p, err := parsePort(os.Args[2])
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		port = p
	}

	_, err := validate(host, port)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	fmt.Printf("service: %s\n", ServiceName)
	fmt.Printf("host:    %q\n", host)
	fmt.Printf("port:    %v (type %T)\n", port, port)
	fmt.Printf("retries: %d\n", MaxRetries)

}
