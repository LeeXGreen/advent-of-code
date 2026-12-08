package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"
)

func reverseString(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func extend_and_extract(originalSeed string, passwordStart int, passwordLength int) string {
	password := originalSeed
	step := 1

	for len(password) < passwordStart+passwordLength {
		startIndex := step - 1
		endIndex := startIndex + step
		substring := password[startIndex:endIndex]
		reversed := reverseString(substring)

		strs := []string{password, reversed}
		password = strings.Join(strs, "")

		fmt.Println("new password is:", password)

		step++
	}

	startIndex := passwordStart - 1
	endIndex := startIndex + passwordLength
	return password[startIndex:endIndex]
}

func main() {
	// 1. Open the file
	file, err := os.Open("input")
	if err != nil {
		log.Fatal(err)
	}
	// Ensure the file closes when the function exits
	defer file.Close()

	// 2. Create a new Scanner
	scanner := bufio.NewScanner(file)

	var originalSeed string
	var passwordStart int
	var passwordLength int

	seedRegexp := regexp.MustCompile(`Seed: (\w+)`)
	startRegexp := regexp.MustCompile(`Password start: (\d+)`)
	lengthRegexp := regexp.MustCompile(`Password length: (\d+)`)

	// 3. Loop through each line
	for scanner.Scan() {
		line := scanner.Text() // Get the line as a string (newline stripped)
		seedSubmatches := seedRegexp.FindStringSubmatch(line)
		if len(seedSubmatches) > 0 {
			originalSeed = seedSubmatches[1]
			continue
		}

		startSubmatches := startRegexp.FindStringSubmatch(line)
		if len(startSubmatches) > 0 {
			num, err := strconv.Atoi(startSubmatches[1])
			if err != nil {
				fmt.Println("Conversion error:", err)
			}
			passwordStart = num
			continue
		}

		lengthSubmatches := lengthRegexp.FindStringSubmatch(line)
		if len(lengthSubmatches) > 0 {
			num, err := strconv.Atoi(lengthSubmatches[1])
			if err != nil {
				fmt.Println("Conversion error:", err)
			}
			passwordLength = num
			continue
		}
	}

	// 4. Check for errors encountered during scanning
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	fmt.Println("Seed is:", originalSeed)
	fmt.Println("Start is:", passwordStart)
	fmt.Println("Length is:", passwordLength)

	password := extend_and_extract(originalSeed, passwordStart, passwordLength)
	fmt.Println("Password is:", password)
}
