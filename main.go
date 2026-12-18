package main

import (
	"fmt"

	"github.com/AcharaChisomSolomon/blog-aggregator-bootdotdev-go/internal/config"
)


func main() {
	configStruct := config.Read()
	configStruct.SetUser("Solo")

	configStruct = config.Read()
	fmt.Printf("%#v\n", configStruct)
}
