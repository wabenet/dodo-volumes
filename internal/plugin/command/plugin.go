package command

import (
	"github.com/spf13/cobra"
	"github.com/wabenet/dodo-core/pkg/plugin"
	"github.com/wabenet/dodo-core/pkg/plugin/command"
)

const name = "volume"

var _ command.Command = &Command{}

type Command struct {
	cmd *cobra.Command
}

func New(m plugin.Manager) *Command {
	return &Command{cmd: NewCommand(m)}
}

func (p *Command) Type() plugin.Type {
	return command.Type
}

func (p *Command) Metadata() plugin.Metadata {
	return plugin.NewMetadata(command.Type, name)
}

func (*Command) Init() (plugin.Config, error) {
	return map[string]string{}, nil
}

func (*Command) Cleanup() {}

func (p *Command) GetCobraCommand() *cobra.Command {
	return p.cmd
}
