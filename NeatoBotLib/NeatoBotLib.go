package NeatoBotLib

import (
	"bytes"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var logger = slog.New(slog.NewTextHandler(io.Discard, nil))

// SetLogger injects a custom logger used for all internal library logging.
// Passing nil resets logging to the default (silent) logger.
func SetLogger(l *slog.Logger) {
	if l == nil {
		logger = slog.New(slog.NewTextHandler(io.Discard, nil))
		return
	}
	logger = l
}

// Robot holds the basic infos about an robot
type Robot struct {
	Serial                            string   `json:"serial"`
	Prefix                            string   `json:"prefix"`
	Name                              string   `json:"name"`
	Model                             string   `json:"model"`
	Timezone                          string   `json:"timezone"`
	SecretKey                         string   `json:"secret_key"`
	PurchasedAt                       string   `json:"purchased_at"`
	LinkedAt                          string   `json:"linked_at"`
	NucleoURL                         string   `json:"nucleo_url"`
	Traits                            []string `json:"traits"`
	ProofOfPurchaseURL                string   `json:"proof_of_purchase_url"`
	ProofOfPurchaseURLValidForSeconds string   `json:"proof_of_purchase_url_valid_for_seconds"`
	ProofOfPurchaseGeneratedAt        string   `json:"proof_of_purchase_generated_at"`
	MacAddress                        string   `json:"mac_address"`
	CreatedAt                         string   `json:"created_at"`
	LatestExplorationMapID            string   `json:"latest_exploration_map_id"`
	PersistentMaps                    []string `json:"persistent_maps"`
}

type robotCommand struct {
	ID      string `json:"reqId"`
	Command string `json:"cmd"`
}

// RobotState holds the status of an robot
type RobotState struct {
	Version int             `json:"version"`
	ReqID   string          `json:"reqId"`
	Result  string          `json:"result"`
	Error   string          `json:"error"`
	Data    json.RawMessage `json:"data"`
	State   State           `json:"state"`
	Action  Action          `json:"action"`

	Cleaning struct {
		Category   int `json:"category"`
		Mode       int `json:"mode"`
		Modifier   int `json:"modifier"`
		SpotWidth  int `json:"spotWidth"`
		SpotHeight int `json:"spotHeight"`
	} `json:"cleaning"`

	Details struct {
		IsCharging        bool `json:"isCharging"`
		IsDocked          bool `json:"isDocked"`
		IsScheduleEnabled bool `json:"isScheduleEnabled"`
		DockHasBeenSeen   bool `json:"dockHasBeenSeen"`
		Charge            int  `json:"charge"`
	} `json:"details"`

	AvailableCommands struct {
		Start    bool `json:"start"`
		Stop     bool `json:"stop"`
		Pause    bool `json:"pause"`
		Resume   bool `json:"resume"`
		GoToBase bool `json:"goToBase"`
	} `json:"availableCommands"`

	AvailableServices struct {
		HouseCleaning  string `json:"houseCleaning"`
		SpotCleaning   string `json:"spotCleaning"`
		ManualCleaning string `json:"manualCleaning"`
		EasyConnect    string `json:"easyConnect"`
		Schedule       string `json:"schedule"`
	} `json:"availableServices"`

	Meta struct {
		ModelName string `json:"modelName"`
		Firmware  string `json:"firmware"`
	} `json:"meta"`
}

// AuthResponse holds the session infos
type AuthResponse struct {
	AccessToken string `json:"access_token"`
	CurrentTime string `json:"current_time"`
	OAuth2      bool   `json:"OAuth2"`
}

// State type for robot status translation
type State int

// Robot status translation
const (
	Invalid State = 0
	Idle    State = 1
	Busy    State = 2
	Paused  State = 3
	Error   State = 4
)

func (state State) String() string {
	names := [...]string{
		"Invalid",
		"Idle",
		"Busy",
		"Paused",
		"Error"}

	if state < Invalid || state > Error {
		return "Invalid"
	}

	return names[state]
}

// Action type for robot action translation
type Action int

// Robot action translation
const (
	INVALID               Action = 0
	HOUSE_CLEANING        Action = 1
	SPOT_CLEANING         Action = 2
	MANUAL_CLEANING       Action = 3
	DOCKING               Action = 4
	USER_MENU_ACTIVE      Action = 5
	SUSPENDED_CLEANING    Action = 6
	UPDATING              Action = 7
	COPYING_LOGS          Action = 8
	RECOVERING_LOCATION   Action = 9
	IEC_TEST              Action = 10
	MAP_CLEANING          Action = 11
	EXPLORING_MAP         Action = 12
	AQUIRING_MAP_IDS      Action = 13
	CREATING_MAP          Action = 14
	SUSPENDED_EXPLORATION Action = 15
)

func (action Action) String() string {
	names := [...]string{
		"Invalid",
		"House Cleaning",
		"Spot Cleaning",
		"Manual Cleaning",
		"Docking",
		"User Menu Active",
		"Suspended Cleaning",
		"Updating",
		"Copying Logs",
		"Recovering Location",
		"Iec Test",
		"Map Cleaning",
		"Exploring map (creating a persistent map)",
		"Acquiring Persistent Map IDs",
		"Creating & Uploading Map",
		"Suspended Exploration"}

	if action < INVALID || action > SUSPENDED_EXPLORATION {
		return "Invalid"
	}

	return names[action]
}

// maxLoggedBodyBytes caps how much of an error response body gets logged,
// so a large HTML error page doesn't flood the log.
const maxLoggedBodyBytes = 1000

func readBodySnippet(r io.Reader) string {
	data, _ := io.ReadAll(io.LimitReader(r, maxLoggedBodyBytes))
	return string(data)
}

func randomHex(n int) (string, error) {
	bytes := make([]byte, n)
	if _, err := rand.Read(bytes); err != nil {
		logger.Error("failed to generate random hex token", slog.Int("length", n), slog.Any("error", err))
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

func makeAuth(rob Robot, commandData []byte) (string, string, string) {
	logger.Debug("building auth signature", slog.String("serial", rob.Serial), slog.String("model", rob.Model))

	vendor := "neato"

	switch rob.Model {
	case "VR200":
		vendor = "vorwerk"
	}

	utcDate := time.Now().UTC().Format("Mon, 02 Jan 2006 15:04:05 GMT")
	commandMessage := strings.Join([]string{strings.ToLower(rob.Serial), utcDate, string(commandData)}, "\n")

	authHMAC := hmac.New(sha256.New, []byte(rob.SecretKey))
	authHMAC.Write([]byte(commandMessage))
	authString := "NEATOAPP " + hex.EncodeToString(authHMAC.Sum(nil))

	CommandURL := rob.NucleoURL + "/vendors/" + vendor + "/robots/" + rob.Serial + "/messages"

	return utcDate, CommandURL, authString
}

// Auth authenticate a user and start a session
func Auth(URL string, Username string, Password string) (retValue AuthResponse) {
	logger.Debug("starting authentication", slog.String("url", URL))

	token, err := randomHex(32)
	if err != nil {
		logger.Error("failed to create auth token, continuing with empty token", slog.Any("error", err))
	}

	client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
	authResp, err := client.PostForm(URL+"sessions", url.Values{"platform": {"ios"}, "email": {Username}, "token": {token}, "password": {Password}})
	if err != nil {
		logger.Error("authentication request failed", slog.String("url", URL), slog.Any("error", err))
		return
	}
	defer authResp.Body.Close()

	if authResp.StatusCode != http.StatusOK {
		logger.Error("authentication request returned non-OK status", slog.String("url", URL), slog.Int("status", authResp.StatusCode), slog.String("body", readBodySnippet(authResp.Body)))
		return
	}

	if err := json.NewDecoder(authResp.Body).Decode(&retValue); err != nil {
		logger.Error("failed to decode authentication response", slog.Any("error", err))
		return
	}

	logger.Info("authentication successful", slog.Bool("oauth2", retValue.OAuth2))
	return
}

// OAuth2Token sets Preauthenticated token for OAuth2
func OAuth2Token(Token string) (retValue AuthResponse) {
	logger.Debug("using preauthenticated oauth2 token")

	retValue.AccessToken = Token
	retValue.CurrentTime = ""
	retValue.OAuth2 = true
	return
}

// GetRobots retrieves infos about all robots
func GetRobots(URL string, Auth AuthResponse) (retValue []Robot) {
	logger.Debug("fetching robot list", slog.String("url", URL), slog.Bool("oauth2", Auth.OAuth2))

	dashReq, err := http.NewRequest("GET", URL+"users/me/robots", nil)
	if err != nil {
		logger.Error("failed to build robots request", slog.Any("error", err))
		return
	}

	if Auth.OAuth2 {
		dashReq.Header.Add("Authorization", "Auth0Bearer "+Auth.AccessToken)
	} else {
		dashReq.Header.Add("Authorization", "Token token="+Auth.AccessToken)
	}

	dashReq.Header.Add("Accept", "application/vnd.neato.beehive.v1+json")

	client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
	dashResp, err := client.Do(dashReq)
	if err != nil {
		logger.Error("robots request failed", slog.String("url", URL), slog.Any("error", err))
		return
	}
	defer dashResp.Body.Close()

	if dashResp.StatusCode != http.StatusOK {
		logger.Error("robots request returned non-OK status", slog.Int("status", dashResp.StatusCode), slog.String("body", readBodySnippet(dashResp.Body)))
		return
	}

	if err := json.NewDecoder(dashResp.Body).Decode(&retValue); err != nil {
		logger.Error("failed to decode robots response", slog.Any("error", err))
		return
	}

	logger.Info("robots retrieved", slog.Int("count", len(retValue)))
	return
}

// GetRobotState returns the state of an robot
func GetRobotState(Auth AuthResponse, rob Robot) (retValue RobotState) {
	logger.Debug("fetching robot state", slog.String("serial", rob.Serial))

	commandData, err := json.Marshal(robotCommand{ID: "1", Command: "getRobotState"})
	if err != nil {
		logger.Error("failed to marshal robot command", slog.String("serial", rob.Serial), slog.Any("error", err))
		return
	}

	utcDate, CommandURL, authString := makeAuth(rob, commandData)

	CommandReq, err := http.NewRequest("POST", CommandURL, bytes.NewBuffer(commandData))
	if err != nil {
		logger.Error("failed to build robot state request", slog.String("serial", rob.Serial), slog.Any("error", err))
		return
	}
	CommandReq.Header.Add("Date", utcDate)
	CommandReq.Header.Add("Authorization", authString)
	CommandReq.Header.Add("Accept", "application/vnd.neato.nucleo.v1")
	CommandReq.Header.Add("Content-type", "application/json")

	client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
	CommandResp, err := client.Do(CommandReq)
	if err != nil {
		logger.Error("robot state request failed", slog.String("serial", rob.Serial), slog.Any("error", err))
		return
	}
	defer CommandResp.Body.Close()

	if CommandResp.StatusCode != http.StatusOK {
		logger.Error("robot state request returned non-OK status", slog.String("serial", rob.Serial), slog.Int("status", CommandResp.StatusCode), slog.String("body", readBodySnippet(CommandResp.Body)))
		return
	}

	if err := json.NewDecoder(CommandResp.Body).Decode(&retValue); err != nil {
		logger.Error("failed to decode robot state response", slog.String("serial", rob.Serial), slog.Any("error", err))
		return
	}

	logger.Info("robot state retrieved", slog.String("serial", rob.Serial), slog.String("state", retValue.State.String()))
	return
}
