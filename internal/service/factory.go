package service

import (
    "go-worker/internal/domain"
    "go-worker/internal/repository"
    "go-worker/internal/usecase"
)

// implement ProcessorFactory for usecase
type ProcessorFactoryImpl struct {
    fileRepo repository.FileRepo
}

func NewProcessorFactory(fr repository.FileRepo) *ProcessorFactoryImpl {
    return &ProcessorFactoryImpl{fileRepo: fr}
}

func (f *ProcessorFactoryImpl) GetProcessor(t string) domain.Processor {
    switch t {
    case "csv":
        return NewCSVProcessor(f.fileRepo)
	case "read_file":
        return domain.NewReadFileProcessor(f.fileRepo)
    // case "image": return NewImageProcessor(...)
    default:
        return nil
    }
}

// make sure it satisfies usecase.ProcessorFactory
var _ usecase.ProcessorFactory = (*ProcessorFactoryImpl)(nil)
