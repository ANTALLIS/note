package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

var notePath string = ".note/"

func printHelpText() {
	fmt.Println("Usage: note [category] [task] - Add a note")
	fmt.Println("       note [category]        - List all notes in a category")
	fmt.Println("       note list              - List all categories")
	fmt.Println("       note help              - Print this help text")
	fmt.Println("       note version           - Print version information")
}

func printVersionText() {
	fmt.Println("note version 0.1.0 written by Antonio Allis")
	fmt.Println("Current notes are stored at ~/" + notePath)
}

func listAllCategories() error {
	fmt.Println("Listing all categories:")
	entries, err := os.ReadDir(notePath)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".note") {
			fmt.Printf("\t%s\n", e.Name())
		}
	}
	return nil
}

func listnotes(category string) error {
	fmt.Printf("Listing notes for %s:\n", category)
	myPath := filepath.Join(notePath, category+".note")
	data, err := os.ReadFile(myPath)
	if err != nil {
		return err
	}

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		if line != "" {
			fmt.Printf("\t%s\n", line)
		}
	}

	return nil
}

func addnote(category string, noteText string) error {
	fmt.Printf("Adding to %s: %s\n", category, noteText)
	myPath := filepath.Join(notePath, category+".note")

	f, err := os.OpenFile(myPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}

	if _, err := f.Write([]byte(" - " + noteText + "\n")); err != nil {
		return err
	}

	return nil
}

func main() {
	homePath, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}
	notePath = filepath.Join(homePath, notePath)

	if len(os.Args) <= 1 {
		printHelpText()
		os.Exit(1)
	}

	if os.Args[1] == "help" {
		printHelpText()
		os.Exit(0)
	}

	if os.Args[1] == "version" {
		printVersionText()
		os.Exit(0)
	}

	if os.Args[1] == "list" {
		err := listAllCategories()
		if err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}

	category := os.Args[1]
	if len(os.Args) == 2 {
		err := listnotes(category)
		if err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}

	task := strings.Join(os.Args[2:], " ")
	addnote(category, task)
	if err != nil {
		log.Fatal(err)
	}
	os.Exit(0)
}
