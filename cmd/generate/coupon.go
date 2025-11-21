package main

import (
	"bufio"
	"compress/gzip"
	"encoding/gob"
	"encoding/json"
	"flag"
	"fmt"
	"main/config"
	"os"
	"path"
	"strings"

	bloom "github.com/bits-and-blooms/bloom/v3"
)

type arrayFiles []string

func (i *arrayFiles) String() string {
	return fmt.Sprintf("%v", *i)
}

func (i *arrayFiles) Set(value string) error {
	*i = append(*i, value)
	return nil
}

func ProcessFile(f string) (*config.CouponFileConfig, error) {
	ip, err := os.Open(f)
	if err != nil {
		return nil, fmt.Errorf("Error opening file: %w", err)
	}
	defer ip.Close()

	var reader *bufio.Reader

	if path.Ext(ip.Name()) == ".gz" {
		gzReader, err := gzip.NewReader(ip)
		if err != nil {
			return nil, fmt.Errorf("Error creating gzip reader: %w", err)
		}
		defer gzReader.Close()
		reader = bufio.NewReader(gzReader)
	} else {
		reader = bufio.NewReader(ip)
	}

	bloom := createBloomFilter(reader)

	op, err := os.Create(ip.Name() + ".gob")
	if err != nil {
		return nil, fmt.Errorf("Error creating output file: %w", err)
	}
	defer op.Close()
	writer := bufio.NewWriter(op)
	encoder := gob.NewEncoder(writer)
	encoder.Encode(bloom)
	return &config.CouponFileConfig{GobFilePath: op.Name(), FilePath: ip.Name()}, nil
}

func createBloomFilter(reader *bufio.Reader) *bloom.BloomFilter {
	bloomFilter := bloom.NewWithEstimates(expectedElements, falsePositiveRate)
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		bloomFilter.AddString(line)
	}
	return bloomFilter
}

// Total coupon in 3 files: 313087705
// assuming one file has 133333334 coupons
// seetting up false positive rate: 0.001
// approx memory usage: 230 MiB
// total memory of all files: 700 MiB
const (
	expectedElements  = 133333334
	falsePositiveRate = 0.001
)

func main() {
	var af arrayFiles
	flag.Var(&af, "file", "-file'./couponbase1.gz' -file'./couponbase2.gz'")
	flag.Parse()
	couponConfig := config.CouponConfig{}
	for _, f := range af {
		couponFileConfig, err := ProcessFile(f)
		if err != nil {
			fmt.Println("Error processing file:", err)
			continue
		}
		couponConfig.CouponFiles = append(couponConfig.CouponFiles, *couponFileConfig)
	}
	f, err := os.Create("coupon_config.json")
	if err != nil {
		fmt.Println("Error creating config file:", err)
		return
	}
	defer f.Close()

	data, err := json.Marshal(couponConfig)
	if err != nil {
		fmt.Println("Error marshaling config to JSON:", err)
		return
	}
	f.Write(data)
}
