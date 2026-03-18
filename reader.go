package main

import (
	"fmt"
	"io"
	"os"
	"unicode/utf8"
)

const maxFileSize = 50 * 1024 * 1024

const (
	errOpenFile    = "failed to open file: %w"
	errReadFile    = "failed to read file: %w"
	errInvalidUTF8 = "invalid UTF-8"
	errFileSize    = "file size exceeds 50 MB"
	errClosedFile  = "file is closed"
)

type ReaderFile struct {
	file io.ReadCloser
	size int64
}

func NewReaderFile(path string) (*ReaderFile, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf(errOpenFile, err)
	}
	
	info, err := file.Stat()
	if err != nil {
		_ = file.Close()
		return nil, fmt.Errorf(errReadFile, err)
	}
	
	return &ReaderFile{
		file: file,
		size: info.Size(),
	}, nil
}

func (r *ReaderFile) Read() ([]byte, error) {
	if r.file == nil {
		return nil, fmt.Errorf(errClosedFile)
	}
	
	if r.size > maxFileSize {
		return nil, fmt.Errorf(errFileSize)
	}
	
	data, err := io.ReadAll(r.file)
	if err != nil {
		return nil, fmt.Errorf(errReadFile, err)
	}
	
	if !utf8.Valid(data) {
		return nil, fmt.Errorf(errInvalidUTF8)
	}
	
	return data, nil
}

func (r *ReaderFile) Close() error {
	if r.file == nil {
		return nil
	}
	
	err := r.file.Close()
	r.file = nil
	return err
}
