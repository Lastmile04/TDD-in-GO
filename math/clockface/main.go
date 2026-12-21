package main

import (
	"os"
	"time"

	"example.com/go-learn/math/svg"
)

func main() {
	t := time.Now()
	clockface.Write(os.Stdout, t)
}
