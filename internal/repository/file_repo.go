package repository

import (
    "bufio"
    "os"
)

type FileRepo interface {
    ReadLines(path string) ([]string, error)
}

type localFileRepo struct{}

func NewLocalFileRepo() FileRepo {
    return &localFileRepo{}
}

func (r *localFileRepo) ReadLines(path string) ([]string, error) {
    f, err := os.Open(path)
    if err != nil {
        return nil, err
    }
    defer f.Close()

    scanner := bufio.NewScanner(f)
    var lines []string
    for scanner.Scan() {
        lines = append(lines, scanner.Text())
    }
    if err := scanner.Err(); err != nil {
        return nil, err
    }
    return lines, nil
}
