package crashreceiver

import (
	"debug/elf"
	"errors"
	"fmt"
	"os"
	"strings"
)

type Mapping struct {
	Start          uint64
	End            uint64
	Offset         uint64
	File           string
	elf            *elf.File
	symbols        []elf.Symbol
	dynamicSymbols []elf.Symbol
}

func (m *Mapping) Symbols() ([]elf.Symbol, error) {
	if err := m.Open(); err != nil {
		return nil, err
	}
	return m.symbols, nil
}

func (m *Mapping) DynamicSymbols() ([]elf.Symbol, error) {
	if err := m.Open(); err != nil {
		return nil, err
	}
	return m.dynamicSymbols, nil
}

func (m *Mapping) Open() error {
	if m.elf != nil {
		return nil
	}

	elf, err := elf.Open(m.File)
	if err != nil {
		return err
	}
	m.elf = elf

	m.symbols, _ = m.elf.Symbols()
	m.dynamicSymbols, _ = m.elf.DynamicSymbols()

	return nil
}

func (m *Mapping) Close() error {
	if m.elf != nil {
		return m.elf.Close()
	}
	return nil
}

type Symbol struct {
	Addr       uint64
	Symbol     string
	File       string
	FileOffset uint64
}

func Symbolize(pid int, addrs []uint64) ([]Symbol, error) {
	mappings, err := loadMappings(pid)
	if err != nil {
		return nil, err
	}

	var symbols []Symbol
	for _, addr := range addrs {
		var symbolName, fileName string
		var fileOffset uint64
		for _, m := range mappings {
			if addr >= m.Start && addr < m.End {
				fileOffset = addr - m.Start + m.Offset
				fileName = m.File
				symbolName, _ = resolveSymbol(m, fileOffset)
				break
			}
		}
		symbols = append(symbols, Symbol{Addr: addr, Symbol: symbolName, File: fileName, FileOffset: fileOffset})
	}

	for _, m := range mappings {
		_ = m.Close()
	}

	return symbols, nil
}

func loadMappings(pid int) ([]*Mapping, error) {
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/maps", pid))
	if err != nil {
		return nil, err
	}

	var mappings []*Mapping
	for _, line := range strings.Split(string(data), "\n") {
		parts := strings.Fields(line)
		if len(parts) < 6 || parts[5] == "" || strings.HasPrefix(parts[5], "[") {
			continue
		}

		var start, end, off uint64
		_, _ = fmt.Sscanf(parts[0], "%x-%x", &start, &end)
		_, _ = fmt.Sscanf(parts[2], "%x", &off)

		m := &Mapping{
			Start:  start,
			End:    end,
			Offset: off,
			File:   parts[5],
		}
		mappings = append(mappings, m)
	}
	return mappings, nil
}

func resolveSymbol(m *Mapping, addr uint64) (string, error) {
	syms, _ := m.Symbols()
	for _, sym := range syms {
		if addr >= sym.Value && addr < sym.Value+sym.Size {
			return sym.Name, nil
		}
	}

	syms, _ = m.DynamicSymbols()
	for _, sym := range syms {
		if addr >= sym.Value && addr < sym.Value+sym.Size {
			return sym.Name, nil
		}
	}

	return "", errors.New("symbol not found")
}
