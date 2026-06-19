package main

import (
    "os"
    "strings"
)

func loadBanner(banner string) ([]string, error) {
    // read the entire font file
    data, err := os.ReadFile(banner)
    if err != nil {
        return nil, err
    }

    output := string(data)

    output = strings.ReplaceAll(output, "\r\n", "\n")

    // split the file into individual lines
    lines := strings.Split(output, "\n")

    return lines, nil
}