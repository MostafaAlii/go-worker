package usecase

import (
    "go-worker/internal/domain"
)

type ProcessUseCase struct {
    // inject factory or dependencies
    Factory ProcessorFactory
}

type ProcessorFactory interface {
    GetProcessor(t string) domain.Processor
}

func NewProcessUseCase(f ProcessorFactory) *ProcessUseCase {
    return &ProcessUseCase{Factory: f}
}

func (uc *ProcessUseCase) Execute(processType, path string, params map[string]string) (domain.ProcessResult, error) {
    p := uc.Factory.GetProcessor(processType)
    if p == nil {
        return domain.ProcessResult{}, ErrProcessorNotFound{Type: processType}
    }
    return p.Process(path, params)
}

type ErrProcessorNotFound struct {
    Type string
}

func (e ErrProcessorNotFound) Error() string {
    return "processor not found: " + e.Type
}