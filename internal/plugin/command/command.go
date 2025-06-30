package command

import (
	"fmt"

	log "github.com/hashicorp/go-hclog"
	"github.com/spf13/cobra"
	core "github.com/wabenet/dodo-core/pkg/config"
	"github.com/wabenet/dodo-core/pkg/plugin"
	"github.com/wabenet/dodo-core/pkg/plugin/runtime"
	"github.com/wabenet/dodo-volumes/internal/config"
)

func NewCommand(m plugin.Manager) *cobra.Command {
	cmd := &cobra.Command{
		Use:   name,
		Short: "Volume plugin subcommands",
	}

	cmd.AddCommand(NewCreateCommand(m))

	return cmd
}

type createOptions struct {
	all bool
}

func NewCreateCommand(m plugin.Manager) *cobra.Command {
	var opts createOptions

	cmd := &cobra.Command{
		Use:                   "create",
		Short:                 "Create a configured volume",
		DisableFlagsInUseLine: true,
		SilenceUsage:          true,
		Args:                  cobra.MinimumNArgs(0),
		RunE: func(_ *cobra.Command, args []string) error {
			volumes, err := config.GetAllVolumes(core.GetConfigFiles()...)
			if err != nil {
				log.L().Error(err.Error())
			}

			if opts.all {
				for _, volume := range volumes {
					if err := createVolume(m, volume); err != nil {
						return err
					}
				}
			} else {
				for _, name := range args {
					if volume, ok := volumes[name]; ok {
						if err := createVolume(m, volume); err != nil {
							return err
						}
					} else {
						fmt.Printf("Skipping volume \"%s\" (no configuration)", name)
					}
				}
			}

			return nil
		},
	}

	flags := cmd.Flags()
	flags.BoolVarP(&opts.all, "all", "", false, "create all configured volumes")

	return cmd
}

func createVolume(m plugin.Manager, volume config.Volume) error {
	rt, err := runtime.GetByName(m, volume.Runtime)
	if err != nil {
		return fmt.Errorf("could not find runtime plugin for %s: %w", volume.Runtime, err)
	}

	if err := rt.CreateVolume(volume.Name); err != nil {
		return fmt.Errorf("could not create volume %s: %w", volume.Name, err)
	}

	fmt.Printf("Created volume \"%s\"", name)

	return nil
}
