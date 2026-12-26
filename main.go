package main

import (
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"log"
	"naghash_bashi/config"
	"naghash_bashi/convertor/ascii"
	hallowCircle "naghash_bashi/convertor/hallow_circle"
	"naghash_bashi/convertor/polygon"
	trigonometry "naghash_bashi/convertor/tigonometery"
	"os"
	"path/filepath"
	"strings"

	_ "golang.org/x/image/webp"
)

const expectedInputLen = 3

var path string
var method config.Method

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
	case ".jpg", ".jpeg", ".png", ".webp":
		return nil
	default:
		return fmt.Errorf("unsupported file format:%q", ext)
	}
}

func validateMethods(method config.Method) error {
	switch method {
	case config.ASCII, config.HallowCircle, config.Trigonometry, config.Polygon:
		return nil
	default:
		return fmt.Errorf("unsupported method %q", method)
	}
}

func validateArgs(args []string) error {

	if len(args) != expectedInputLen {
		return errors.New("invalid number of arguments")
	}

	if err := validateFilePath(args[1]); err != nil {
		return errors.New(err.Error())
	}

	if err := validateMethods(config.Method(args[2])); err != nil {
		return errors.New(err.Error())
	}

	return nil
}

func convert(img image.Image, method config.Method) error {
	switch method {
	case config.ASCII:
		err := ascii.AsciiConvert(img)
		if err != nil {
			return err
		}
	case config.HallowCircle:
		err := hallowCircle.HallowCircleConvert(img)
		if err != nil {
			return err
		}
	case config.Trigonometry:
		err := trigonometry.TrigonometryConvert(img)
		if err != nil {
			return err
		}
	case config.Polygon:
		{
			err := polygon.PolygonConvert(img)
			if err != nil {
				return err
			}
		}
	default:
		err := ascii.AsciiConvert(img)
		if err != nil {
			return err
		}
	}
	return nil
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
		log.Fatal(err)
		os.Exit(1)
	}

	path = os.Args[1]
	method = config.Method(os.Args[2])

	img, err := loadImage(path)
	if err != nil {
		log.Fatal(err)
		os.Exit(1)
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
		os.Exit(1)
	}

	if err := cfg.Validate(method); err != nil {
		log.Fatal(err)
		os.Exit(1)
	}

	if err := convert(img, method); err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}

}
