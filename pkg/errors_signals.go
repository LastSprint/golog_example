package pkg

import "errors"

var (
	ErrNotFound            = errors.New("[sig] not found")
	ErrBadInput            = errors.New("[sig] bad input")
	ErrAlreadyExist        = errors.New("[sig] already exist")
	ErrFailedDependency    = errors.New("[sig] failed dependency")
	ErrUnexpectedBehaviour = errors.New("[sig] unexpected bahaviour")
	ErrCancelled           = errors.New("[sig] cancelled")
)
