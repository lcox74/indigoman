package internal

import (
	"fmt"
	"os"
)

func NoError(err error) {
	if err != nil {
		fmt.Printf("error: got an error when expected none\n\t%v\n", err)
		os.Exit(1)
	}
}
