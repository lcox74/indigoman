package internal

import (
	"bufio"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/kljensen/snowball/english"
)

type Document struct {
	ID   string // File ID `bintrans.1`
	Path string // Path to file `man1/bintrans.1`

	// These two are the split from `.Dt`
	Name    string // Name `bintrans`
	Section string // Section `1`

	Alias  []string // Files that use this as their source
	Source string   // If sourcing another file (aliasing)

	fields map[string]string // Each section and their content
}

type DocumentAnalysed struct {
	ID          string
	TotalTokens int

	fields map[string][]string
}

func Parse(path string) (Document, error) {
	path = filepath.Clean(path)

	file, err := os.Open(path)
	NoError(err)
	defer file.Close()

	doc := Document{
		ID:   filepath.Base(path),
		Path: path,

		Alias:  []string{},
		fields: make(map[string]string),
	}

	activeField := ""
	activeContent := ""

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.ToLower(strings.TrimSpace(scanner.Text()))
		if line == "" || strings.HasPrefix(line, `.\"`) || strings.HasPrefix(line, `'\"`) {
			continue
		}

		// Macros are matched in lowercase as the line has been lowercased. This
		// covers both the mdoc (`.Dt`, `.Sh`) and man (`.TH`, `.SH`) styles.
		macro, args, _ := strings.Cut(line, " ")
		args = strings.TrimSpace(args)

		switch macro {
		case ".dt": // Document Title
			doc.Name, doc.Section, _ = strings.Cut(args, " ")
			continue

		case ".so": // Sourcing
			if activeField == "" {
				doc.Source = filepath.Base(args)
			}
			continue

		case ".sh": // Rotate Section Field
			if activeField != "" {
				doc.fields[activeField] += activeContent
			}

			activeField = strings.ToUpper(strings.Trim(args, `"`))
			activeContent = ""
			continue
		}

		// Remove macro and end symbols and add to the content
		fields := strings.Fields(line)
		fields = slices.DeleteFunc(fields, func(f string) bool {
			return strings.HasPrefix(f, ".")
		})
		for i := range fields {
			fields[i] = strings.TrimSuffix(fields[i], ".")
			fields[i] = strings.TrimSuffix(fields[i], ",")
			fields[i] = strings.TrimSuffix(fields[i], "!")
			fields[i] = strings.TrimSuffix(fields[i], "?")
		}

		activeContent += strings.Join(fields, " ") + " "

	}
	NoError(scanner.Err())

	// Flush the last section
	if activeField != "" {
		doc.fields[activeField] += activeContent
	}

	// Alias files don't have a title, use the file name instead
	if doc.Name == "" {
		name := strings.TrimSuffix(doc.ID, filepath.Ext(doc.ID))
		doc.Name = strings.ToLower(name)
	}

	return doc, nil
}

// ResolveAliases will strip docs that sources a parent and then adds the
// name to the parent as a reference.
func ResolveAliases(docs []Document) []Document {
	docMap := make(map[string]Document, len(docs))

	for i := range docs {
		docMap[docs[i].ID] = docs[i]
	}

	tombstone := make([]string, 0)
	for id, docs := range docMap {
		if docs.Source == "" {
			continue
		}

		if _, ok := docMap[docs.Source]; ok {
			modDoc := docMap[docs.Source]
			modDoc.Alias = append(docMap[docs.Source].Alias, docs.Name)
			docMap[docs.Source] = modDoc

		}
		tombstone = append(tombstone, id)
	}

	for _, d := range tombstone {
		delete(docMap, d)
	}

	return slices.Collect(maps.Values(docMap))
}

// Analyse a document and convert it into tokens per field along with
// additional filtering and stemming.
func Analyse(d Document) DocumentAnalysed {
	da := DocumentAnalysed{
		ID:     d.ID,
		fields: make(map[string][]string),
	}

	for field, content := range d.fields {
		tokens := strings.Fields(content)

		switch field {
		case "NAME", "SYNOPSIS", "EXAMPLES":
			// Filter Stop Words
			tokens = slices.DeleteFunc(tokens, func(t string) bool {
				return english.IsStopWord(t)
			})

		default:
			// Filter Stop Words
			tokens = slices.DeleteFunc(tokens, func(t string) bool {
				return english.IsStopWord(t)
			})

			// Peform Stemming
			for t := range tokens {
				tokens[t] = english.Stem(tokens[t], false)
			}

		}

		da.fields[field] = tokens
		da.TotalTokens += len(tokens)
	}

	// Add Aliases for more searchability
	da.fields["ALIASES"] = d.Alias

	return da
}
