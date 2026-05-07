package main

import (
	"encoding/binary"
	"errors"
	"fmt"

	"github.com/pierrec/lz4/v4"
)

const magicNumber = "mozLz40\x00"

var (
	ErrUnrecognizedFormat = errors.New("unrecognized input format")
	ErrMalformedInput     = errors.New("malformed input")
)

func Decompress(src []byte) ([]byte, error) {
	magic := len(magicNumber)
	if len(src) < magic+4 || string(src[:magic]) != magicNumber {
		return nil, ErrUnrecognizedFormat
	}

	decompressedSize := binary.LittleEndian.Uint32(src[magic : magic+4])
	compressed := src[magic+4:]

	dst := make([]byte, decompressedSize)
	n, err := lz4.UncompressBlock(compressed, dst)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrMalformedInput, err)
	}
	return dst[:n], nil
}

func Compress(src []byte) ([]byte, error) {
	magic := len(magicNumber)
	bound := lz4.CompressBlockBound(len(src))

	dst := make([]byte, magic+4+bound)
	copy(dst, magicNumber)
	binary.LittleEndian.PutUint32(dst[magic:], uint32(len(src)))

	n, err := lz4.CompressBlock(src, dst[magic+4:], nil)
	if err != nil {
		return nil, fmt.Errorf("compression failed: %w", err)
	}
	if n == 0 {
		return nil, errors.New("compression failed: data not compressible within dst bounds")
	}
	return dst[:magic+4+n], nil
}
