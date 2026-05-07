package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

const version = "0.1.0"

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	var doCompress bool
	var doExtract bool
	var showVersion bool

	flag.BoolVar(&doCompress, "z", false, "compress to mozlz4")
	flag.BoolVar(&doCompress, "compress", false, "compress to mozlz4")
	flag.BoolVar(&doExtract, "x", false, "decompress mozlz4 (default)")
	flag.BoolVar(&doExtract, "extract", false, "decompress mozlz4 (default)")
	flag.BoolVar(&showVersion, "version", false, "print version")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "mozlz4 %s\n", version)
		fmt.Fprintf(os.Stderr, "Decompress and compress mozlz4 files.\n\n")
		fmt.Fprintf(os.Stderr, "Usage: mozlz4 [flags] <input> [output]\n\n")
		fmt.Fprintf(os.Stderr, "  input   input file, - for stdin\n")
		fmt.Fprintf(os.Stderr, "  output  output file, - for stdout (default: -)\n\n")
		fmt.Fprintf(os.Stderr, "Flags:\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	if showVersion {
		fmt.Println(version)
		return nil
	}

	if doCompress && doExtract {
		return errors.New("-z and -x are mutually exclusive")
	}

	args := flag.Args()
	if len(args) < 1 {
		flag.Usage()
		return errors.New("parse flags")
	}

	ifilename := args[0]
	ofilename := "-"
	if len(args) >= 2 {
		ofilename = args[1]
	}

	ibuffer, err := readAll(ifilename)
	if err != nil {
		return err
	}

	var obuffer []byte
	if doCompress {
		obuffer, err = Compress(ibuffer)
		if err != nil {
			return fmt.Errorf("failed to compress: %w", err)
		}
	} else {
		obuffer, err = Decompress(ibuffer)
		if err != nil {
			return fmt.Errorf("failed to decompress: %w", err)
		}
	}

	return writeAll(obuffer, ofilename)
}

func readAll(filename string) ([]byte, error) {
	var r io.Reader
	if filename == "-" {
		r = os.Stdin
	} else {
		f, err := os.Open(filename)
		if err != nil {
			return nil, fmt.Errorf("unable to open %s: %w", filename, err)
		}
		defer f.Close()
		r = f
	}
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("unable to read %s: %w", filename, err)
	}
	return data, nil
}

func writeAll(data []byte, filename string) error {
	var w io.Writer
	if filename == "-" {
		w = os.Stdout
	} else {
		f, err := os.Create(filename)
		if err != nil {
			return fmt.Errorf("unable to create %s: %w", filename, err)
		}
		defer f.Close()
		w = f
	}
	if _, err := w.Write(data); err != nil {
		return fmt.Errorf("unable to write to %s: %w", filename, err)
	}
	return nil
}
