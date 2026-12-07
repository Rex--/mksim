package mk12

import (
	"bufio"
	"io"
	"os"
	"strconv"
)

// LoadPObjFile loads an object file produced by pdpnasm into 4096-word PDP-8 memory.
func LoadPObjFile(filename string) (mem [4096]uint16, err error) {
	objFile, err := os.Open(filename)
	if err != nil {
		return mem, err
	}
	defer objFile.Close()

	scanner := bufio.NewScanner(objFile)
	var addr uint16
	for scanner.Scan() {
		rawData, err := strconv.ParseUint(scanner.Text(), 8, 16)
		if err != nil {
			return mem, err
		}
		data := uint16(rawData)

		// If the 13th bit is set it's an address
		if data > WordMask {
			addr = data & WordMask
		} else {
			mem[addr] = data & WordMask
			addr = (addr + 1) & WordMask
		}
	}
	if err := scanner.Err(); err != nil {
		return mem, err
	}

	return mem, nil
}

// LoadRIMFile loads a binary file in PDP-8 RIM format into 4096-word memory.
func LoadRIMFile(filename string) (mem [4096]uint16, err error) {
	rimFile, err := os.Open(filename)
	if err != nil {
		return mem, err
	}
	defer rimFile.Close()

	rimReader := bufio.NewReader(rimFile)

	// Skip over leading 0o200 leader bytes
	for {
		b, err := rimReader.Peek(1)
		if err == io.EOF {
			return mem, nil
		}
		if err != nil {
			return mem, err
		}
		if b[0] != 0o200 {
			break
		}
		if _, err := rimReader.Discard(1); err != nil {
			return mem, err
		}
	}

	// Loop until EOF or trailing 0o200 bytes
	block := make([]byte, 4)
	for {
		read, err := io.ReadFull(rimReader, block)
		if err == io.EOF {
			break
		}
		if err == io.ErrUnexpectedEOF {
			if read > 0 && block[0] == 0o200 {
				break
			}
			return mem, io.ErrUnexpectedEOF
		}
		if err != nil {
			return mem, err
		}

		if block[0] == 0o200 {
			break
		}
		if (block[0]>>6)&1 != 1 {
			return mem, os.ErrInvalid
		}

		addr := ((uint16(block[0]&0o77) << 6) | uint16(block[1]&0o77)) & WordMask
		data := ((uint16(block[2]&0o77) << 6) | uint16(block[3]&0o77)) & WordMask
		mem[addr] = data
	}

	return mem, nil
}
