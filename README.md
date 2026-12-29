# go-excel-cleaner

A command-line tool written in Go that reads a product list from an Excel file, separates valid rows from invalid ones, and reports what is wrong with each invalid row.

**Status:** in progress

## Why this project

Product lists kept in Excel often contain missing codes, negative prices, or text where a number should be. Checking them by hand is slow. This tool does the checking before the data goes into another system.

All data used in this project is made up.

## Tech stack

- Go 1.27.5
- [excelize](https://github.com/xuri/excelize) for reading Excel files

## Getting started

Requires Go 1.27.5 or later.

```
git clone https://github.com/stephen-sugiarto/go-excel-cleaner.git
cd go-excel-cleaner
go run .
```

The program reads `products.xlsx` from the project folder and prints how many products it contains. The sample file has 24 made-up products, some with mistakes on purpose.

## Features

- [x] Read an Excel file and show the number of products
- [x] Show a clear error when the file cannot be opened

## Planned

- [ ] Choose the file from the command line
- [ ] Validate each row
- [ ] Write a clean file and an error report
- [ ] Unit tests
- [ ] Process rows concurrently

## Author

Stephen Sugiarto. The code is written by Stephen as a learning project, with AI used for code review and documentation.
