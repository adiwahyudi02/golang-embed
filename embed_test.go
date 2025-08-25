package golangembed

import (
	_ "embed"
	"fmt"
	"io/fs"
	"os"
	"testing"
)

//go:embed version.txt
var version string

func TestString(t *testing.T) {
	fmt.Println(version)
}

//go:embed logo.png
var logo []byte

func TestByte(t *testing.T) {
	// this will save new image from logo.png
	err := os.WriteFile("new_logo.png", logo, fs.ModePerm)
	if err != nil {
		panic(err)
	}
}