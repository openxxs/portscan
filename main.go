package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"sync"
)

var PORT_SCAN_FILE = [...]string{"/proc/net/raw", "/proc/net/raw6", "/proc/net/tcp", "/proc/net/tcp6", "/proc/net/udp", "/proc/net/udp6", "/proc/net/udplite", "/proc/net/udplite6"}

// var PORT_SCAN_FILE = [...]string {"./raw", "./raw6", "./tcp", "./tcp6", "./udp", "./udp6", "./udplite", "./udplite6"}
var SPECIAL_AVAILABLE_PORTS = [...]int{80, 443, 53, 8080, 2379, 4001}

const AVAILABLE_PORT_START int = 20000
const AVAILABLE_PORT_END int = 20009

type Set struct {
	m map[interface{}]bool
	sync.RWMutex
}

func NewSet() *Set {
	return &Set{
		m: map[interface{}]bool{},
	}
}

func (s *Set) Add(item interface{}) {
	s.Lock()
	defer s.Unlock()
	s.m[item] = true
}

func (s *Set) Remove(item interface{}) {
	s.Lock()
	defer s.Unlock()
	delete(s.m, item)
}

func (s *Set) Has(item interface{}) bool {
	s.RLock()
	defer s.RUnlock()
	_, ok := s.m[item]
	return ok
}

func (s *Set) Len() int {
	s.RLock()
	defer s.RUnlock()
	return len(s.m)
}

func (s *Set) Clear() {
	s.Lock()
	defer s.Unlock()
	s.m = map[interface{}]bool{}
}

func (s *Set) IsEmpty() bool {
	return s.Len() == 0
}

func (s *Set) List() []interface{} {
	s.RLock()
	defer s.RUnlock()
	list := []interface{}{}
	for item := range s.m {
		list = append(list, item)
	}
	return list
}

// parseLocalPort returns the local port encoded in a /proc/net/* line.
// Each data line starts with a slot number and a local_address field such as
// "0100007F:1F90"; the port is the hexadecimal part after the final colon.
func parseLocalPort(line string) (int, bool) {
	fields := strings.Fields(line)
	if len(fields) < 2 {
		return 0, false
	}
	i := strings.LastIndexByte(fields[1], ':')
	if i < 0 {
		return 0, false
	}
	port, err := strconv.ParseUint(fields[1][i+1:], 16, 16)
	if err != nil {
		return 0, false
	}
	return int(port), true
}

func scanFile(file string, portSet *Set) {
	portInfo, err := os.ReadFile(file)
	if err != nil {
		log.Println("[ERROR] read file error: ", err.Error())
		return
	}
	for idx, line := range strings.Split(string(portInfo), "\n") {
		if idx == 0 {
			continue
		}
		if port, ok := parseLocalPort(line); ok {
			portSet.Add(port)
		}
	}
}

func main() {
	portSet := NewSet()
	for _, file := range PORT_SCAN_FILE {
		scanFile(file, portSet)
	}
	var availablePorts []int
	aport := AVAILABLE_PORT_START
	for aport <= AVAILABLE_PORT_END {
		if !portSet.Has(aport) {
			availablePorts = append(availablePorts, aport)
		}
		aport++
	}
	for _, bport := range SPECIAL_AVAILABLE_PORTS {
		if !portSet.Has(bport) {
			availablePorts = append(availablePorts, bport)
		}
	}
	for _, port := range availablePorts {
		fmt.Println(port)
	}
}
