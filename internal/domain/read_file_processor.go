package domain

import (
    "go-worker/internal/repository"
)

type ReadFileProcessor struct {
    Repo repository.FileRepo
}

func NewReadFileProcessor(repo repository.FileRepo) *ReadFileProcessor {
    return &ReadFileProcessor{Repo: repo}
}

func (p *ReadFileProcessor) Process(path string, params map[string]string) (ProcessResult, error) {
    lines, err := p.Repo.ReadLines(path)
    if err != nil {
        return ProcessResult{}, err
    }

    sum := 0.0
    //for _, line := range lines {
        // لو فيه أرقام في السطر نجمعهم
        // parse logic لو تحب تحطه هنا
    //}

    return ProcessResult{
        RowsCount: len(lines),
        Sum:       sum,
        Message:   "file read successfully",
    }, nil
}