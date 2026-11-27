package main

import (
	"bufio"
	"bytes"
	"fmt"
	"go/format"
	"go/token"
	"io"
	"log"
	"os"
	"strings"
)

type endpoint struct {
	name, path    string
	input, output string
}

func main() {
	log.SetFlags(0)
	catalog, err := os.Open("api.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer catalog.Close()

	generated, err := generate(catalog)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("endpoints_gen.go", generated, 0644); err != nil {
		log.Fatal(err)
	}
}

func generate(catalog io.Reader) ([]byte, error) {
	endpoints, models, err := readCatalog(catalog)
	if err != nil {
		return nil, err
	}

	var output bytes.Buffer
	fmt.Fprintln(&output, "// Code generated from api.txt by go generate; DO NOT EDIT.")
	fmt.Fprintln(&output, "\npackage sungrow")
	fmt.Fprintln(&output, "\nimport (\n\"context\"\n\"encoding/json\"\n)")
	fmt.Fprintln(&output, "\nconst (")
	for _, endpoint := range endpoints {
		fmt.Fprintf(&output, "%s Endpoint = %q\n", endpoint.name, endpoint.path)
	}
	fmt.Fprintln(&output, ")")
	output.WriteString(models)

	for _, endpoint := range endpoints {
		if endpoint.output == "" {
			continue
		}
		parameters, input := "ctx context.Context", "nil"
		if endpoint.input != "-" {
			parameters += ", input " + endpoint.input
			input = "input"
		}
		fmt.Fprintf(&output, "\nfunc (c *Client) %s(%s) (%s, error) {\n", endpoint.name, parameters, endpoint.output)
		fmt.Fprintf(&output, "return callTyped[%s](ctx, c, %s, %s)\n}\n", endpoint.output, endpoint.name, input)
	}
	return format.Source(output.Bytes())
}

func readCatalog(catalog io.Reader) ([]endpoint, string, error) {
	var endpoints []endpoint
	var models strings.Builder
	var inStruct bool

	scanner := bufio.NewScanner(catalog)
	for lineNumber := 1; scanner.Scan(); lineNumber++ {
		line := scanner.Text()
		fields := strings.Fields(line)
		if len(fields) == 0 || strings.HasPrefix(fields[0], "#") {
			continue
		}
		if line[0] == ' ' || line[0] == '\t' {
			if !inStruct || len(fields) != 3 || !token.IsExported(fields[0]) || !token.IsIdentifier(fields[0]) {
				return nil, "", fmt.Errorf("api.txt:%d: expected an indented GoName GoType json_name field", lineNumber)
			}
			fmt.Fprintf(&models, "%s %s", fields[0], fields[1])
			if fields[2] != "-" {
				fmt.Fprintf(&models, " `json:%q`", fields[2])
			}
			fmt.Fprintln(&models)
			continue
		}
		if inStruct {
			fmt.Fprintln(&models, "}")
			inStruct = false
		}
		if len(fields) < 2 || !token.IsExported(fields[1]) || !token.IsIdentifier(fields[1]) {
			return nil, "", fmt.Errorf("api.txt:%d: expected an exported declaration name", lineNumber)
		}
		switch fields[0] {
		case "endpoint":
			if (len(fields) != 3 && len(fields) != 5) || !strings.HasPrefix(fields[2], "/") ||
				strings.HasPrefix(fields[2], "//") || strings.ContainsAny(fields[2], "?#") {
				return nil, "", fmt.Errorf("api.txt:%d: expected endpoint Name /path [Input Output]", lineNumber)
			}
			route := endpoint{name: fields[1], path: fields[2]}
			if len(fields) == 5 {
				route.input, route.output = fields[3], fields[4]
			}
			endpoints = append(endpoints, route)
		case "struct":
			if len(fields) != 2 {
				return nil, "", fmt.Errorf("api.txt:%d: expected struct Name", lineNumber)
			}
			fmt.Fprintf(&models, "\ntype %s struct {\n", fields[1])
			inStruct = true
		case "alias":
			if len(fields) != 3 {
				return nil, "", fmt.Errorf("api.txt:%d: expected alias Name GoType", lineNumber)
			}
			fmt.Fprintf(&models, "\ntype %s = %s\n", fields[1], fields[2])
		default:
			return nil, "", fmt.Errorf("api.txt:%d: unknown declaration %q", lineNumber, fields[0])
		}
	}
	if inStruct {
		fmt.Fprintln(&models, "}")
	}
	return endpoints, models.String(), scanner.Err()
}
