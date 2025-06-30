package config

import (
	"github.com/hashicorp/go-multierror"
	"github.com/wabenet/dodo-config/pkg/cuetils"
	"github.com/wabenet/dodo-config/pkg/includes"
	"github.com/wabenet/dodo-config/pkg/spec"
)

func GetAllVolumes(filenames ...string) (map[string]Volume, error) {
	var errs error

	volumes := map[string]Volume{}

	resolved, err := includes.ResolveIncludes(filenames...)
	if err != nil {
		errs = multierror.Append(errs, err)

		return volumes, errs
	}

	for _, filename := range resolved {
		value, err := cuetils.ReadYAMLFileWithSpec(spec.CueSpec, filename)
		if err != nil {
			errs = multierror.Append(errs, err)

			continue
		}

		if p, ok, err := cuetils.Extract(value, "volumes", cuetils.Map(VolumeFromStruct)); err != nil {
			errs = multierror.Append(errs, err)

			continue
		} else if ok {
			for name, volume := range p {
				volumes[name] = volume
			}
		}
	}

	return volumes, errs
}
