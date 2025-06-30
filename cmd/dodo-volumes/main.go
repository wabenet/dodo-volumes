package main

import (
	"os"

	plugin "github.com/wabenet/dodo-volumes"
)

func main() {
	os.Exit(plugin.RunMe())
}
