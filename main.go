package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

/**
 * @author Daren Ileleji
 * @version 1.0.0
 * @date 2025-11-28
 * @fileoverview This program will ask for the amount of cents you have, then convert it into dollars
 */

func main() {
	// Variables
	var totalCents int
	var cents int
	var dollars int

	// Input
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Input the cents please: ")
	centsString, _ := reader.ReadString('\n')
	centsString = strings.TrimSpace(centsString) // remove newline

	// Process
	totalCents, _ = strconv.Atoi(centsString)
	dollars = totalCents / 100
	cents = totalCents % 100

	// Output
	fmt.Printf("That is %d dollars and %d cents.\n", dollars, cents)
	fmt.Println("\nDone.")
}
