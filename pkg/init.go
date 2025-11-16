package pkg

import (
	"os"
)

func init() {
	_frameFileRootPath = os.Getenv("TRACED_ERR_FRA_FILE_ROOT")
}
