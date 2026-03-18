# CLI File Processor

A Go learning project: a command-line utility for analyzing file content.

## Description

This project is a small CLI utility that reads a file and provides basic statistics about its content.

This project helps practice working with:

- command-line arguments
- files
- strings
- buffered input
- Go's standard library

## Features

- reading text from a file
- counting the number of lines, words, and characters
- printing the result to the console

## How It Works

1. The user runs the program from the terminal, passing a file path as an argument.
2. The program reads the file's content.
3. It calculates the line, word, and character counts.
4. It prints the results to the console.

## Project Structure

- `main.go` — entry point
- `reader.go` — file reading
- `processor.go` — text processing
- `cli.go` — command-line argument handling
- `go.mod` — Go module

## Running

### Requirements
- Go 1.26+

### Example Usage

`go run . path/to/your/file.txt`