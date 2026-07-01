package main

import (
	"bufio"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
)

type Document struct {
	Path  string
	Count int // number of terms
	Terms []string
	Tf    map[string]float64
}

type Result struct {
	Path  string
	Score float64
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: indexer <directory>")
		os.Exit(1)
	}

	dir := os.Args[1]
	docs, err := indexDirectory(dir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error indexing directory:", err)
		os.Exit(1)
	}
	allTerms := computeTFs(docs)
	idf := computeIDF(docs, allTerms)

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		term := scanner.Text()
		query := tokenize(term)
		for _, q := range query {
			results := lookup(q, docs, idf)
			fmt.Printf("== %s (%d)\n", q, len(results))
			for i, r := range results {
				if i >= 50 {
					break
				}
				fmt.Printf("%2d. %s  (score: %.6f)\n", i+1, r.Path, r.Score)
			}
			if len(results) == 0 {
				fmt.Println("  (no documents found)")
			}
			fmt.Println()
		}

		if err := scanner.Err(); err != nil {
			fmt.Fprintln(os.Stderr, "Error reading stdin:", err)
		}

	}
}

func tokenize(text string) []string {
	text = strings.ToLower(text)
	termPattern := regexp.MustCompile(`[a-zA-Z]+('[a-zA-Z]+)*`)
	terms := termPattern.FindAllString(text, -1)
	return terms
}

func indexDirectory(dir string) ([]*Document, error) {
	var docs []*Document

	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if strings.ToLower(filepath.Ext(path)) != ".txt" {
			return nil
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		rel, err := filepath.Rel(dir, path)
		if err != nil {
			rel = path
		}

		terms := tokenize(string(data))

		doc := &Document{
			Path:  rel,
			Terms: terms,
			Tf:    make(map[string]float64),
		}
		docs = append(docs, doc)
		return nil
	})

	return docs, err
}

func computeTFs(docs []*Document) []string {
	var wg sync.WaitGroup
	for _, d := range docs {
		wg.Add(1)
		// (a) How do you avoid data races?
		// We launch a new go-routine for each document. Each go-routine operates on a
		// distinct *Document pointer ('doc') and modifies only that document's fields
		// (doc.Tf and doc.Count). Since there are no concurrent writes to the same
		// memory location, data races are avoided.
		go func(doc *Document) {
			defer wg.Done()
			// (c) How do you handle errors in go-routines?
			// The operations performed here (iterating over a slice, updating a map,
			// arithmetic division) are in-memory computations that do not return errors.
			// Therefore, no explicit error handling is needed within this go-routine.
			for _, t := range doc.Terms {
				doc.Tf[t] += 1.0
			}
			doc.Count = len(doc.Terms)
			for t := range doc.Tf {
				doc.Tf[t] /= float64(doc.Count)
			}
		}(d)
	}
	// (b) Why is your solution deadlock-free?
	// We use a sync.WaitGroup to wait for all go-routines to finish. Since every
	// launched go-routine will eventually complete its computation and call wg.Done(),
	// the wg.Wait() call in the main routine will not block indefinitely.
	wg.Wait()

	termSet := make(map[string]struct{})
	for _, d := range docs {
		for t := range d.Tf {
			termSet[t] = struct{}{}
		}
	}
	allTerms := make([]string, 0, len(termSet))
	for t := range termSet {
		allTerms = append(allTerms, t)
	}
	sort.Strings(allTerms)
	return allTerms
}

// Pmap executes a function f in parallel for each document and sends the result to channel r.
func Pmap(docs []*Document, allTerms []string, f func(*Document, []string) map[string]int, r chan map[string]int) {
	for _, e := range docs {
		go func(doc *Document, r chan map[string]int) {
			// (a) How do you avoid data races?
			// The results of the parallel computations are sent to a shared channel 'r'.
			// Sending to a channel is a concurrency-safe operation in Go, which prevents data races.
			// (c) How do you handle errors in go-routines?
			// The mapper function 'f' performs in-memory set operations and does not return errors.
			r <- f(doc, allTerms)
		}(e, r)
	}
}

// Reduce aggregates N results from channel r using the combiner function g.
func Reduce(N int, r chan map[string]int, g func(map[string]int, map[string]int) map[string]int, a map[string]int) map[string]int {
	for range N {
		// (a) How do you avoid data races?
		// The reduction step happens sequentially in a single go-routine by reading from
		// the channel. This ensures that the shared accumulator map 'a' is modified
		// safely without concurrent access.
		a = g(a, <-r)
	}
	return a
}

func computeIDF(docs []*Document, allTerms []string) map[string]float64 {
	r := make(chan map[string]int)
	docCount := len(docs)
	idf := make(map[string]float64)

	// (b) Why is your solution deadlock-free?
	// This uses a map-reduce pattern. Pmap launches 'docCount' go-routines, and each
	// performs exactly one send operation to the channel 'r'.
	Pmap(docs, allTerms, func(doc *Document, allTerms []string) map[string]int {
		m := make(map[string]bool)
		for t := range doc.Tf {
			m[t] = true
		}
		n := make(map[string]int)
		for t := range m {
			if m[t] {
				n[t] = 1
			}
		}
		return n
	}, r)

	// (b) Why is your solution deadlock-free?
	// The Reduce function performs exactly 'docCount' receive operations from the same
	// channel 'r'. Because the number of sends guarantees to match the number of receives,
	// all operations will eventually complete, and the solution is deadlock-free.
	idfCounts := Reduce(docCount, r, func(a, b map[string]int) map[string]int {
		for k, v := range b {
			a[k] += v
		}
		return a
	}, make(map[string]int))

	for _, t := range allTerms {
		df := idfCounts[t]
		if df > 0 {
			idf[t] = math.Log(float64(docCount) / float64(df))
		} else {
			idf[t] = 0.0
		}
	}

	return idf
}

func lookup(term string, docs []*Document, idf map[string]float64) []Result {
	term = strings.ToLower(term)
	var res []Result
	for _, d := range docs {
		cnt := d.Tf[term]
		if cnt == 0 {
			continue
		}
		score := cnt * idf[term]
		res = append(res, Result{Path: d.Path, Score: score})

	}
	sort.Slice(res, func(i, j int) bool { return res[i].Score > res[j].Score })
	return res
}
