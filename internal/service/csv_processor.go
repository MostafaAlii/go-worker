package service

import (
    "go-worker/internal/domain"
    "go-worker/internal/repository"
    "strconv"
    "strings"
)

type CSVProcessor struct {
    repo repository.FileRepo
}

func NewCSVProcessor(r repository.FileRepo) *CSVProcessor {
    return &CSVProcessor{repo: r}
}

func (c *CSVProcessor) Process(path string, params map[string]string) (domain.ProcessResult, error) {
    lines, err := c.repo.ReadLines(path)
    if err != nil {
        return domain.ProcessResult{}, err
    }
    var sum float64
    var rows int
    // simple: split by comma, attempt to sum column "col" if provided index param "col_index"
    colIndex := -1
    if v, ok := params["col_index"]; ok {
        if idx, err := strconv.Atoi(v); err == nil {
            colIndex = idx
        }
    }

    for _, l := range lines {
        if strings.TrimSpace(l) == "" {
            continue
        }
        rows++
        if colIndex >= 0 {
            parts := strings.Split(l, ",")
            if colIndex < len(parts) {
                if f, err := strconv.ParseFloat(strings.TrimSpace(parts[colIndex]), 64); err == nil {
                    sum += f
                }
            }
        }
    }
    res := domain.ProcessResult{
        RowsCount: rows,
    }
    if colIndex >= 0 {
        res.Sum = sum
    }
    res.Message = "processed"
    return res, nil
}