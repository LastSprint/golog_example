package pkg

import (
	"context"
	"fmt"
	"runtime"
)

const (
	tracedErrorCallersSkip = 3
)

var _tracedErrCapturedSizeDepth = 32

func SetTracedErrCapturedSizeDepth(val int) {
	_tracedErrCapturedSizeDepth = val
}

type TracedError struct {
	error

	traceID     string
	stackFrames []frame

	ctx context.Context
}

func TracedErrFromCtx(ctx context.Context, err error) *TracedError {
	return &TracedError{
		error:       err,
		ctx:         ctx,
		stackFrames: callers(),
	}
}

func (e *TracedError) GetTraceID() string {
	return CtxGetTraceID(e.ctx)
}

func (e *TracedError) GetFStackTrace() string {
	traceStr := ""
	for _, fr := range e.stackFrames {
		traceStr += "\t"+fr.String() + "\n"
	}
	return fmt.Sprintf("%s\n%+v", e.traceID, traceStr)
}

func callers() []frame {
	callers := make([]uintptr, _tracedErrCapturedSizeDepth)
	n := runtime.Callers(tracedErrorCallersSkip, callers)

	if n == 0 {
		fmt.Println("n is 0")
		return nil
	}

	result := make([]frame, 0, n)

	frames := runtime.CallersFrames(callers)
	for {
		frval, more := frames.Next()

		locFrVal := frame{
			file: frval.File,
			fn:   frval.Function,
			ln:   frval.Line,
		}

		result = append(result, locFrVal)

		if !more {
			break
		}
	}

	return result
}
