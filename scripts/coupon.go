package main

import (
	"bufio"
	"compress/gzip"
	"flag"
	"fmt"
	"os"
	"path"
	"runtime"
	"strings"

	iradix "github.com/hashicorp/go-immutable-radix"
)

type arrayFiles []string

func (i *arrayFiles) String() string {
	return fmt.Sprintf("%v", *i)
}

func (i *arrayFiles) Set(value string) error {
	*i = append(*i, value)
	return nil
}

func Example_arrayFlags_String() {
	af := arrayFiles{"a", "b"}
	fmt.Println(af.String())
	// Output:
	// [a b]
}

func createTrie(reader *bufio.Reader) map[string]struct{} {
	_ = iradix.New()
	scanner := bufio.NewScanner(reader)
	cnt := 0
	set := make(map[string]struct{})
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		set[line] = struct{}{}
		// radix, _, _ = radix.Insert([]byte(line), nil)
		cnt++
	}
	fmt.Printf("Total lines processed: %d\n", cnt)
	return set
}

func main() {
	var af arrayFiles
	flag.Var(&af, "file", "-file'./couponbase1.gz' -file'./couponbase2.gz'")
	flag.Parse()
	for _, f := range af {
		f, err := os.Open(f)
		if err != nil {
			fmt.Println("Error opening file:", err)
			continue
		}
		defer f.Close()

		var reader *bufio.Reader

		if path.Ext(f.Name()) == ".gz" {
			gzReader, err := gzip.NewReader(f)
			if err != nil {
				fmt.Println("Error creating gzip reader:", err)
				continue
			}
			defer gzReader.Close()
			reader = bufio.NewReader(gzReader)
		} else {
			reader = bufio.NewReader(f)
		}

		var memStats runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&memStats)
		fmt.Printf("Memory Usage Before Processing %s: Alloc = %v MiB\n", f.Name(), memStats.Alloc/1024/1024)
		createTrie(reader)
		runtime.GC()
		runtime.ReadMemStats(&memStats)
		fmt.Printf("Memory Usage After Processing %s: Alloc = %v MiB\n", f.Name(), memStats.Alloc/1024/1024)
		// Process the file

	}
}
