# Progress

Project: go-excel-cleaner
Stack: Go 1.27.5, excelize v2.11.1
Start date: 29 Dec 2026
Target finish: 31 Dec 2026
Current day: 1 of 3 finished
Buffer days left: 9

## Done
- 29 Dec: tools ready, repository created, Go module set up
- 29 Dec: Go refresher on struct, slice, map, and error (in warmup-go)
- 29 Dec: opens an Excel file, handles a missing file, and counts the products

## Next
- Read the filename from the command line (first task on 30 Dec)
- Handle an empty Excel file
- Validate each row: code, name, price, stock, duplicate code
- Error report with row numbers, in the same order as the Excel file
- Unit tests

## Blockers
- Needs a complete list of validation rules, and a way to check that they are correct

## Decisions
- Price is int64, because float64 gives rounding errors with money
- Product code is a string, so codes like 00123 keep their zeros

## Schedule changes
- 29 Dec: worked past 17:00 after a longer break
- Filename from the command line moved to 30 Dec
- The interface exercise was skipped

## Written by AI
- README.md and docs/PROGRESS.md
- Syntax examples for map, range, error, and return came from the review chat

## Skills proven
- None yet, the self-test is on 31 Dec

## To review
- Maps: understood after a second explanation, practise again
- Stopping with return after an error
