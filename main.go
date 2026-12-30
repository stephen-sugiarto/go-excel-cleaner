package main

import (
	"fmt"
	"os"

	"github.com/xuri/excelize/v2"
)

func main() {
	programArgument := len(os.Args)
	if programArgument > 2 || programArgument < 2 {
		fmt.Println("Usage: go-excel-cleaner <file.xlsx>")
		return
	}

	file, err := excelize.OpenFile(os.Args[1])
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("file opened")
	defer file.Close()

	rows, err := file.GetRows("Sheet1")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println(len(rows)-1, "products found")

}

/*
func textValidation(text string, code string, header string) (string, error) {
	if text == "" {
		return "", fmt.Errorf(header, "cannot be empty.")
	}
	return text, nil
}

func priceParseAndValidation(text string, productCode string, header string) (int64, error) {
	if text == "" {
		return 0, fmt.Errorf("Product %q header %q cannot be empty.", productCode, header)
	}
	newNumber, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("Product %q header %q (%q) is not a number: %w", productCode, header, text, err)
	}

	if newNumber < 0 {
		return 0, fmt.Errorf("Product %q header %q cannot be negative.", productCode, header)
	}

	return newNumber, nil
}
*/
