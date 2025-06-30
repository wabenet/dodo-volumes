package config

import (
	"fmt"

	"cuelang.org/go/cue"
	"github.com/wabenet/dodo-config/pkg/cuetils"
)

type Volume struct {
	Name    string
	Runtime string
}

func VolumeFromStruct(name string, value cue.Value) (Volume, error) {
	out := Volume{Name: name}

	if p, ok, err := cuetils.Extract(value, "name", cuetils.String); err != nil {
		return out, fmt.Errorf("invalid config for %s: %w", "name", err)
	} else if ok {
		out.Name = p
	}

	if p, ok, err := cuetils.Extract(value, "runtime", cuetils.String); err != nil {
		return out, fmt.Errorf("invalid config for %s: %w", "runtime", err)
	} else if ok {
		out.Runtime = p
	}

	return out, nil
}
