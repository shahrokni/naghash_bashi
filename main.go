package main

import (
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"naghash_bashi/convertor"
	"os"
	"path/filepath"
	"strings"

	_ "golang.org/x/image/webp"
)

type Method string

const (
	ASCII  Method = "ASCII"
	Circle Method = "Circle"
)

const expectedInputLen = 3

var path string
var method Method

func validateFilePath(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("invalid file path: %w", err)
	}

	if !info.Mode().IsRegular() {
		return fmt.Errorf("%q is not a regular file", path)
	}

	ext := strings.ToLower(filepath.Ext(path))

	switch ext {
	case ".jpg", "jpeg", ".png", ".webp":
		return nil
	default:
		return fmt.Errorf("unsupported file format:%q", ext)
	}
}

func validateMethods(method Method) error {
	switch method {
	case ASCII, Circle:
		return nil
	default:
		return fmt.Errorf("unsupported method %q", method)
	}
}

func validateArgs(args []string) error {
	var errs []error
	if len(args) != expectedInputLen {
		errs = append(errs, errors.New("invalid number of arguments"))
	}

	if err := validateFilePath(args[1]); err != nil {
		errs = append(errs, errors.New(err.Error()))
	}

	if err := validateMethods(Method(args[2])); err != nil {
		errs = append(errs, errors.New(err.Error()))
	}

	if len(errs) > 0 {
		return errors.Join(errs...)
	}

	return nil
}

func circleConvert(img image.Image) {
	bounds := img.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			// pixel := img
		}
	}
}

func convert(img image.Image, method Method) {
	switch method {
	case ASCII:
		convertor.AsciiConvert(img)
	case Circle:
		convertor.CircleConvert(img)
	default:
		convertor.AsciiConvert(img)
	}
}

func loadImage(path string) (image.Image, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	img, _, err := image.Decode(file)
	return img, err
}

func main() {

	if len(os.Args) == 0 {
		fmt.Printf("no args received!")
		os.Exit(1)
	}

	err := validateArgs(os.Args)
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}

	path = os.Args[1]
	method = Method(os.Args[2])

	img, err := loadImage(path)
	if err != nil {
		fmt.Println(err.Error())
	}

	convert(img, method)
}
