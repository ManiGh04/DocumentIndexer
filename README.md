# Document Indexer in Go

A command-line document indexer written in Go. The program scans a directory of `.txt` files, builds an index of the terms inside them, and allows the user to search for words through standard input. Results are ranked using TF-IDF scoring.

## Features

* Recursively indexes `.txt` files in a given directory
* Tokenizes text into searchable terms
* Computes term frequency for each document
* Computes inverse document frequency across all documents
* Ranks search results using TF-IDF
* Uses goroutines and channels for parallel processing
* Prints the top matching documents for each query term

## Technologies Used

* Go
* Goroutines
* Channels
* TF-IDF ranking
* File system traversal

## Project Structure

```text
.
├── README.md
├── go.mod
├── indexer.go
└── TestDir/
    └── sample text files
```

## Running the Project

Make sure Go is installed on your system.

Clone the repository:

```bash
git clone https://github.com/YOUR-USERNAME/document-indexer-go.git
cd document-indexer-go
```

Run the indexer with a directory of text files:

```bash
go run . ./TestDir
```

Then type a search term and press Enter:

```text
hamlet
```

The program will print a ranked list of matching documents.

You can also pipe a query into the program:

```bash
echo "hamlet" | go run . ./TestDir
```

## Example Output

```text
== hamlet (3)
 1. plays/hamlet.txt  (score: 0.012345)
 2. plays/other-file.txt  (score: 0.004321)
 3. sonnets/example.txt  (score: 0.001234)
```
