package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func main() {
	// Connect to the server
	conn, err := net.Dial("tcp", "localhost:8080")
	if err != nil {
		fmt.Println("Error connecting:", err)
		return
	}
	defer conn.Close()

	// Read user input
	fmt.Print("Enter message: ")
	reader := bufio.NewReader(os.Stdin)
	text, _ := reader.ReadString('\n')

	// Send message to server
	fmt.Fprintf(conn, text)

	// Read server response
	message, _ := bufio.NewReader(conn).ReadString('\n')
	fmt.Println("Server says:", message)
	
}
