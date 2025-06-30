package plugin

import (
	"os"

	"github.com/wabenet/dodo-core/pkg/plugin"
	"github.com/wabenet/dodo-core/pkg/plugin/command"
	commandimpl "github.com/wabenet/dodo-volumes/internal/plugin/command"
)

func RunMe() int {
	m := plugin.Init()

	if os.Getenv(plugin.MagicCookieKey) == plugin.MagicCookieValue {
		m.ServePlugins()

		return 0
	}

	if err := NewCommand(m).GetCobraCommand().Execute(); err != nil {
		return 1
	}

	return 0
}

func IncludeMe(m plugin.Manager) {
	m.IncludePlugins(NewCommand(m))
}

func NewCommand(m plugin.Manager) command.Command {
	return commandimpl.New(m)
}
