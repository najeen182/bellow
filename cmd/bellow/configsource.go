package main

import (
	"errors"
	"flag"
	"os"

	"github.com/najeen182/bellow/internal/config"
)

const configFlag = "config"

// loadConfig reads BELLOW_CONFIG when it is set, otherwise the -config file.
// Setting both is a mistake worth stopping for.
func loadConfig(flags *flag.FlagSet, path string) (config.Config, error) {
	inline, ok := os.LookupEnv(config.EnvConfig)
	if !ok {
		return config.Load(path)
	}
	explicit := false
	flags.Visit(func(f *flag.Flag) { explicit = explicit || f.Name == configFlag })
	if explicit {
		return config.Config{}, errors.New(config.EnvConfig + " and -config are both set; use one")
	}
	return config.Parse([]byte(inline), config.EnvConfig)
}
