package constant

import (
	"errors"
	"fmt"
	"strings"
)

var StackTypeMapping = map[string]TUNStack{
	strings.ToLower(TunSystem.String()): TunSystem,
	strings.ToLower(TunMips.String()):   TunMips,
}

const (
	TunMips TUNStack = iota
	TunSystem
)

type TUNStack int

// UnmarshalText unserialize TUNStack
func (e *TUNStack) UnmarshalText(data []byte) error {
	name := strings.ToLower(string(data))
	mode, exist := StackTypeMapping[name]
	if !exist {
		if name == "gvisor" || name == "mixed" {
			return fmt.Errorf("tun stack %s is disabled in this build (taproom-slim)", name)
		}
		return errors.New("invalid tun stack")
	}
	*e = mode
	return nil
}

// MarshalText serialize TUNStack with json
func (e TUNStack) MarshalText() ([]byte, error) {
	return []byte(e.String()), nil
}

func (e TUNStack) String() string {
	switch e {
	case TunSystem:
		return "System"
	case TunMips:
		return "Mips"
	default:
		return "unknown"
	}
}
