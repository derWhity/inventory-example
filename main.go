package main

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/derWhity/inventory-example/internal/repo"
	"github.com/derWhity/inventory-example/internal/service"
	"github.com/derWhity/inventory-example/internal/transport"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

const (
	envVarPrefix = "APP"

	confKeyLogLevel          = "log.level"
	confKeyDBFile            = "db.file"
	confKeyDBMigrationSource = "db.migration.source"
	confKeyListen            = "listen"
	confKeyWebhookURL        = "webhook.url"
	confKeyAssignmentLimit   = "assignment.limit"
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

	computerService, err := initServices(repository, conf)
	dieOnError(err, "Failed to initialize services")

	tp, err := initTransport(computerService)
	dieOnError(err, "Failed to initialize transport")

	dieOnError(tp.Run(conf.GetString(confKeyListen)), "Failed to start HTTP transport")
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
	conf.SetDefault(confKeyLogLevel, "debug")
	conf.SetDefault(confKeyDBFile, "./app.db")
	conf.SetDefault(confKeyDBMigrationSource, "file://./dbmigrations")
	conf.SetDefault(confKeyListen, ":3000")
	conf.SetDefault(confKeyWebhookURL, "http://notifier:8080/api/notify")
	conf.SetDefault(confKeyAssignmentLimit, 3)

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
	// special handling for Gin
	if newLevel != logrus.DebugLevel {
		gin.SetMode(gin.ReleaseMode)
	}
	return nil
}

func initRepo(conf *viper.Viper) (repo.Repo, error) {
	return repo.NewSQLiteRepo(conf.GetString(confKeyDBFile), conf.GetString(confKeyDBMigrationSource))
}

func initServices(repository repo.Repo, conf *viper.Viper) (service.Computer, error) {
	notificationSvc, err := service.NewWebhookNotificationService(conf.GetString(confKeyWebhookURL))
	if err != nil {
		return nil, err
	}
	computerSvc := service.NewComputerService(
		repository,
		conf.GetUint(confKeyAssignmentLimit),
		notificationSvc,
	)

	return computerSvc, nil
}

func initTransport(computerService service.Computer) (transport.HTTPTransport, error) {
	return transport.NewHTTPTransport(computerService)
}
