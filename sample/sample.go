package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"log/slog"
	"os"
	"strings"

	"github.com/waringer/NeatoBotLib"
)

type configuration struct {
	MetaURL     string `json:"URL"`
	EMail       string `json:"eMail"`
	Password    string `json:"password"`
	OAuth2Token string `json:"OAuth2Token"`
	LogLevel    string `json:"logLevel"`
}

var conf configuration

func parseLogLevel(s string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

func main() {
	confFile := flag.String("c", "sample.conf", "config file to use")
	logLevelFlag := flag.String("loglevel", "", "log level override (debug|info|warn|error)")
	flag.Parse()

	err := loadConfig(*confFile)
	if err != nil {
		log.Println("can't read conf file", *confFile)
		saveConfig(*confFile)
	}

	effectiveLevel := conf.LogLevel
	if *logLevelFlag != "" {
		effectiveLevel = *logLevelFlag
	}

	appLogger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: parseLogLevel(effectiveLevel),
	}))
	NeatoBotLib.SetLogger(appLogger)

	auth := NeatoBotLib.Auth(conf.MetaURL, conf.EMail, conf.Password)
	if auth.AccessToken == "" {
		auth = NeatoBotLib.OAuth2Token(conf.OAuth2Token)
	}

	robots := NeatoBotLib.GetRobots(conf.MetaURL, auth)

	for _, rob := range robots {
		state := NeatoBotLib.GetRobotState(auth, rob)
		fmt.Println(state)
	}

	// Example of how to use a custom robot configuration instead of fetching robots from the API
	// customRob := NeatoBotLib.Robot{
	// 	Name:      "your_robot_name",
	// 	Model:     "VR200",
	// 	NucleoURL: "https://nucleo.ksecosys.com:4443",
	// 	Serial:    "serial_number",
	// 	SecretKey: "secret_key",
	// }
	// state := NeatoBotLib.GetRobotState(auth, customRob)
	// fmt.Println(state)
}

func loadConfig(filename string) error {
	DefaultConf := configuration{MetaURL: "", EMail: "", Password: ""}

	bytes, err := os.ReadFile(filename)
	if err != nil {
		conf = configuration{}
		return err
	}

	err = json.Unmarshal(bytes, &DefaultConf)
	if err != nil {
		conf = configuration{}
		return err
	}

	conf = DefaultConf
	return nil
}

func saveConfig(filename string) error {
	bytes, err := json.MarshalIndent(conf, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, bytes, 0644)
}
