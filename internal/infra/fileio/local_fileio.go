package fileio

import (
    "io"
    "os"
)

func SaveFile(dstPath string, r io.Reader) error {
    f, err := os.Create(dstPath)
    if err != nil {
        return err
    }
    defer f.Close()
    _, err = io.Copy(f, r)
    return err
}