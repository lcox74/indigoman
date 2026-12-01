package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/kljensen/snowball/english"
	"github.com/lcox74/indigoman/internal"
)

const MacSDK = "/Library/Developer/CommandLineTools/SDKs/MacOSX.sdk/usr/share/man"

func ScanForDocuments(dir string) []internal.Document {
	documents := make([]internal.Document, 0)

	err := filepath.Walk(dir, func(path string, info fs.FileInfo, err error) error {
		internal.NoError(err)

		if !info.IsDir() {
			doc, err := internal.Parse(path)
			internal.NoError(err)

			documents = append(documents, doc)
		}

		return nil
	})
	internal.NoError(err)

	return documents
}

// TODO: Data structure for the index

func indexCmd(args []string) {
	path := MacSDK
	if len(args) > 0 {
		path = filepath.Clean(args[0])
	}

	documents := ScanForDocuments(path)
	documents = internal.ResolveAliases(documents)

	// Build the Index
	idx := internal.NewIndex()
	for _, doc := range documents {
		analysed := internal.Analyse(doc)
		idx.Add(analysed)
	}

	// Save the Index
	out, _ := os.Create("index.json")
	json.NewEncoder(out).Encode(idx)
	out.Close()
}

func TokeniseQuery(args []string) []string {
	query := make([]string, 0)

	for _, arg := range args {
		arg = strings.ToLower(arg)

		if english.IsStopWord(arg) {
			continue
		}

		query = append(query, arg)
		if stem := english.Stem(arg, false); arg != stem {
			query = append(query, stem)
		}
	}

	return query
}

func searchCmd(args []string) {
	query := TokeniseQuery(args)

	idxFile, _ := os.Open("index.json")

	idx := &internal.Index{}
	json.NewDecoder(idxFile).Decode(idx)
	idxFile.Close()

	results := idx.Search(query)

	for _, k := range results[:min(10, len(results))] {
		fmt.Printf("%s: %f\n", k.DocID, k.Score)
	}
}

func usage() {
	fmt.Printf("Usage: %s <command>\n", os.Args[0])
	fmt.Printf("commands:\n")
	fmt.Printf("    index [path]       Defaults to index to MacOS SDK man files\n")
	fmt.Printf("    search <query...>  Search the index with a given query\n")
	os.Exit(1)
}

func main() {
	if len(os.Args) < 2 {
		usage()
	}

	switch os.Args[1] {
	case "index":
		indexCmd(os.Args[2:])
	case "search":
		searchCmd(os.Args[2:])
	default:
		usage()
	}
}
