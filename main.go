package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"strings"
)

func main() {
	// Define command-line flag for the URL
	urlPtr := flag.String("url", "", "Amazon S3 pre-signed URL to the TSV file")
	flag.Parse()

	// Check if URL is provided
	if *urlPtr == "" {
		fmt.Println("Error: Please provide a valid S3 pre-signed URL using the -url flag")
		fmt.Println("Usage: go run tsv_to_json.go -url=<your-s3-pre-signed-url>")
		os.Exit(1)
	}

	// Fetch data from URL
	resp, err := http.Get(*urlPtr)
	if err != nil {
		fmt.Printf("Error fetching data: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Printf("Error: received status code %d\n", resp.StatusCode)
		os.Exit(1)
	}

	// Read TSV data
	var headers []string
	items := make(map[string]map[string]string)
	itemCount := 0

	scanner := bufio.NewScanner(resp.Body)
	firstLine := true
	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Split(line, "\t")

		if firstLine {
			// Store headers from the first line
			headers = fields
			firstLine = false
			continue
		}

		// Create item map for each row
		item := make(map[string]string)
		var productID string
		for i, value := range fields {
			if i < len(headers) {
				item[headers[i]] = value
				if headers[i] == "product-id" {
					productID = value
				}
			}
		}

		// Only add item if product-id exists and is non-empty
		if productID != "" {
			items[productID] = item
			itemCount++
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("Error reading data: %v\n", err)
		os.Exit(1)
	}

	// Create final JSON structure
	output := map[string]interface{}{
		"items": items,
		"total": itemCount,
	}

	// Create JSON file
	file, err := os.Create("output.json")
	if err != nil {
		fmt.Printf("Error creating JSON file: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	// Encode JSON with indentation
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(output); err != nil {
		fmt.Printf("Error encoding JSON: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Data successfully exported to output.json")
}
