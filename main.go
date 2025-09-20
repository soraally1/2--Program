package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func main() {
	// List available txt files in input folder
	fmt.Println("File yang tersedia di folder input:")
	files, err := os.ReadDir("input")
	if err != nil {
		fmt.Printf("Error membaca folder input: %v\n", err)
		return
	}

	// Filter only .txt files
	var txtFiles []os.DirEntry
	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(strings.ToLower(file.Name()), ".txt") {
			txtFiles = append(txtFiles, file)
		}
	}

	if len(txtFiles) == 0 {
		fmt.Println("Tidak ada file .txt di folder input")
		return
	}

	// Display available files
	for i, file := range txtFiles {
		fmt.Printf("%d. %s\n", i+1, file.Name())
	}

	// Get user selection
	var choice int
	fmt.Printf("Pilih nomor file (1-%d): ", len(txtFiles))
	fmt.Scanln(&choice)

	// Validate choice
	if choice < 1 || choice > len(txtFiles) {
		fmt.Println("Pilihan tidak valid")
		return
	}

	// Get selected file
	selectedFile := txtFiles[choice-1]
	fileName := strings.TrimSuffix(selectedFile.Name(), filepath.Ext(selectedFile.Name()))

	// Construct full file path
	filePath := filepath.Join("input", selectedFile.Name())

	// Open and read file
	file, err := os.Open(filePath)
	if err != nil {
		fmt.Printf("Error membuka file: %v\n", err)
		return
	}
	defer file.Close()

	// Count letters
	letterCount := make(map[rune]int)
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		for _, char := range line {
			// Count all characters (letters, numbers, symbols)
			letterCount[char]++
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("Error membaca file: %v\n", err)
		return
	}

	// Display results
	fmt.Printf("Nama file: %s\n", fileName)
	fmt.Println("--------------")
	fmt.Println("Statistik huruf:")
	fmt.Println("------------")

	// Sort characters for consistent output
	var chars []rune
	for char := range letterCount {
		chars = append(chars, char)
	}
	sort.Slice(chars, func(i, j int) bool {
		return chars[i] < chars[j]
	})

	// Display character counts
	for _, char := range chars {
		fmt.Printf("%c: %d\n", char, letterCount[char])
	}

	fmt.Println("-------------")
}
