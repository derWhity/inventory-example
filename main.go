package main

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/derWhity/inventory-example/internal/repo"
	"github.com/derWhity/inventory-example/internal/service"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

const (
	envVarPrefix = "APP"

	confKeyLogLevel          = "log.level"
	confKeyDBFile            = "db.file"
	confKeyDBMigrationSource = "db.migration.source"
	confKeyListen            = "listen"
)

var levelMap = map[string]logrus.Level{
	"debug": logrus.DebugLevel,
	"info":  logrus.InfoLevel,
	"warn":  logrus.WarnLevel,
	"error": logrus.ErrorLevel,
}

func main() {
	// Basic configuration
	conf, err := initConfig()
	dieOnError(err, "Failed to load configuration")

	dieOnError(initLogger(conf), "Failed to initialize logger")

	repository, err := initRepo(conf)
	dieOnError(err, "Failed to initialize repository")

	computerService, err := initServices(repository)
	dieOnError(err, "Failed to initialize computer service")

	dieOnError(initTransport(computerService), "Failed to initialize transport")
}

func dieOnError(err error, msg string) {
	if err != nil {
		logrus.WithError(err).Fatal(msg)
	}
}

func initConfig() (*viper.Viper, error) {
	conf := viper.New()
	conf.AddConfigPath(".")
	conf.AddConfigPath(filepath.Join(".", "config"))
	conf.SetConfigName("config")
	conf.SetConfigType("toml")
	conf.SetEnvPrefix(envVarPrefix)
	conf.SetEnvKeyReplacer(strings.NewReplacer("-", "_", ".", "_", " ", "_", ":", "_"))
	logrus.Debugf("Configuration env var prefix set to '%s_'", envVarPrefix)
	conf.AutomaticEnv()

	// Set the defaults for our application so that in theory no config file is needed
	conf.SetDefault(confKeyLogLevel, "warn")
	conf.SetDefault(confKeyDBFile, "./app.db")
	conf.SetDefault(confKeyDBMigrationSource, "file://./dbmigrations")
	conf.SetDefault(confKeyListen, ":3000")

	if err := conf.ReadInConfig(); err != nil {
		if strings.Contains(err.Error(), "Config File \"config\" Not Found in") {
			logrus.Debug("No configuration file found.")
		} else {
			return nil, err
		}
	}
	return conf, nil
}

func initLogger(conf *viper.Viper) error {
	newLevel, ok := levelMap[strings.ToLower(conf.GetString(confKeyLogLevel))]
	if !ok {
		return fmt.Errorf("unknown log level %#v", conf.GetString(confKeyLogLevel))
	}
	logrus.SetLevel(newLevel)
	return nil
}

func initRepo(conf *viper.Viper) (repo.Repo, error) {
	return repo.NewSQLiteRepo(conf.GetString(confKeyDBFile), conf.GetString(confKeyDBMigrationSource))
}

func initServices(repository repo.Repo) (service.Computer, error) {
	return nil, nil
}

func initTransport(computerService service.Computer) error {
	return nil
}
