package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"lesiw.io/unparam"
)

func main() { singlechecker.Main(unparam.Analyzer) }
