package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()
	apiKey := os.Getenv("API_KEY")

	reader := bufio.NewReader(os.Stdin)

	fmt.Print("MoMo Number: ")
	number, _ := reader.ReadString('\n')

	fmt.Print("Amount: ")
	amount, _ := reader.ReadString('\n')

	fmt.Print("Description: ")
	description, _ := reader.ReadString('\n')

	fmt.Println("\nProcessing...")

	fmt.Println("\n=== Result ===") fmt.Println("API Key:", apiKey) 
	fmt.Println("Number:", strings.TrimSpace(number)) 
	fmt.Println("Amount:", strings.TrimSpace(amount)) 
	fmt.Println("Description:", strings.TrimSpace(description)) 
	fmt.Println("Status: SUCCESS")
}// File for Review
