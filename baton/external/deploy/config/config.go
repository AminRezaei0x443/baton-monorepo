package config

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"

	deployctx "RelayerDeploy/context"

	"github.com/blend/go-sdk/filelock"
)

// Adds relevant config information to the given context
func WithConfigContext(ctx context.Context) context.Context {
	config_file_location := os.Getenv(BATON_CONFIG_ENV)
	if config_file_location == "" {
		config_file_location = DEFAULT_CONFIG
	}

	ctx_2 := context.WithValue(ctx, deployctx.GetCtxKey(CTX_CONFIG_FILE), config_file_location)
	config, err := NewConfig(ctx_2)
	if err != nil {
		return ctx
	}

	return context.WithValue(ctx_2, deployctx.GetCtxKey(CTX_CONFIG), config)
}

func EmptyConfigData() ConfigData {
	return ConfigData{
		Chains:          []ChainData{},
		ChainNeighbours: make(map[string][]Neighbour),
		Connected:       false,
		ChainChannels:   make(map[string]ChannelsInfo),
	}
}

// Creates and returns a new config object
func NewConfig(ctx context.Context) (*Config, error) {
	file_name, ok := ctx.Value(deployctx.GetCtxKey(CTX_CONFIG_FILE)).(string)
	if !ok {
		return nil, errors.New("config file name from context is not a string")
	}

	return &Config{
		Filename: file_name,
		File:     nil,
		Data:     EmptyConfigData(),
	}, nil
}

func (c *Config) Lock() {
	c.mu.Lock()
}

func (c *Config) UnLock() {
	c.mu.Unlock()
}

func (c *Config) openFile() error {
	if _, err := os.Stat(c.Filename); errors.Is(err, os.ErrNotExist) {
		c.File, err = os.Create(c.Filename)
		if err != nil {
			return err
		}
		return nil
	}

	f, err := os.OpenFile(c.Filename, os.O_RDWR, 0666)
	if err != nil {
		return err
	}

	c.File = f
	filelock.Lock(c.File)

	return nil
}

func (c *Config) closeFile() {
	if c.File != nil {
		c.File.Close()
		filelock.Unlock(c.File)
		c.File = nil
	}
}

// Reads in the configuration data
func (c *Config) Read() (ConfigData, error) {
	err := c.openFile()
	if err != nil {
		return EmptyConfigData(), err
	}
	defer c.closeFile()

	file_len := int64(0)
	conf_bytes := make([]byte, 0)
	output := make([]byte, 100)
	n, err := c.File.ReadAt(output, file_len)
	for {
		if err == nil || errors.Is(err, io.EOF) {
			// continue reading
			conf_bytes = append(conf_bytes, output...)
			file_len += int64(n)

			// done
			if errors.Is(err, io.EOF) {
				break
			}

			output = make([]byte, 100)
			n, err = c.File.ReadAt(output, file_len)
		} else {
			return EmptyConfigData(), err
		}
	}

	// file is empty
	if file_len == 0 {
		return EmptyConfigData(), nil
	}

	var config_data ConfigData
	err = json.Unmarshal(conf_bytes[:file_len], &config_data)
	if err != nil {
		return EmptyConfigData(), err
	}

	if config_data.ChainNeighbours == nil {
		config_data.ChainNeighbours = make(map[string][]Neighbour)
	}

	if config_data.ChainChannels == nil {
		config_data.ChainChannels = make(map[string]ChannelsInfo)
	}

	return config_data, nil
}

// Writes to config file. Caller must have locked the file
// beforehand.
func (c *Config) Write(config *ConfigData) error {
	err := c.openFile()
	if err != nil {
		return err
	}
	defer c.closeFile()

	c.File.Truncate(0)

	conf_bytes, err := json.Marshal(config)
	if err != nil {
		return err
	}

	_, err = c.File.Write(conf_bytes)

	return err
}

// Clears the config file
func (c *Config) Clear() error {
	err := c.openFile()
	if err != nil {
		return err
	}
	defer c.closeFile()

	return c.File.Truncate(0)
}
