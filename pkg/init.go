package pkg

import (
	"os"
)

func init() {
	_frameFileRootPath = os.Getenv("TRACED_ERR_FRAME_FILE_ROOT")
}
