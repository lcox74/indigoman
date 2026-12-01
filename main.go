package main

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/lcox74/indigoman/internal"
)

const MacSDK = "/Library/Developer/CommandLineTools/SDKs/MacOSX.sdk/usr/share/man"

func indexCmd(args []string) {
	path := MacSDK
	if len(args) > 0 {
		path = filepath.Clean(args[0])
	}

	fmt.Printf("indexing path [%s]...\n", path)

	index := make(internal.DocsIndex, 0)
	err := filepath.Walk(path, func(path string, info fs.FileInfo, err error) error {
		internal.NoError(err)

		if !info.IsDir() {

			buffer, _ := os.ReadFile(path)

			toks := internal.Lex([]rune(string(buffer)))
			freq := internal.TokenFreq(toks)

			total := 0
			uniq := 0
			for _, n := range freq {
				total += n
				uniq += 1
			}

			index[path] = internal.DocIndex{
				Total: total,
				Uniq:  uniq,
				Toks:  freq,
			}
		}

		return nil
	})
	internal.NoError(err)

	fmt.Printf("writting to index file [index.json]...\n")
	out, _ := os.Create("index.json")
	defer out.Close()

	if err := json.NewEncoder(out).Encode(index); err != nil {
		fmt.Printf("error: failed to write index to file")
	}
}

func searchCmd(args []string) {
	query := slices.Collect(internal.Lex([]rune(strings.Join(args, " "))))

	indexFile, _ := os.Open("index.json")

	index := make(internal.DocsIndex)
	json.NewDecoder(indexFile).Decode(&index)

	docsNum := len(index)

	scores := make(map[string]float32)
	for _, term := range query {
		docs := internal.DocumentFreq(term, index)

		idf := float32(math.Log10(float64(docsNum) / math.Max(1.0, float64(len(docs)))))

		for doc, idx := range docs {
			scores[doc] += float32(idx.Toks[term]) / float32(idx.Total) * idf
		}
	}

	keys := slices.SortedFunc(maps.Keys(scores), func(a, b string) int {
		return cmp.Compare(scores[b], scores[a])
	})

	for _, k := range keys[:10] {
		fmt.Printf("%s: %f\n", k, scores[k])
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
