# NeatoBotLib

This is an unofficial API client which can help you to interact with the Neato cloudservices which are used to control you Neato Connected vacuum robot.

Thanks to [Lars Brillert @kangguru](https://github.com/kangguru) who reverse engineered the Neato API from which this library is ported from. Port is based on https://github.com/kangguru/botvac

## Installation

```
go get github.com/waringer/NeatoBotLib/NeatoBotLib
```

## Usage
Check [sample/sample.go](sample/sample.go) for a complete, runnable example: it authenticates (falling back to an OAuth2 token if username/password auth fails), fetches all robots, and prints each robot's current state in a loop.

Currently the following functions are available in the NeatoBotLib package:

* `Auth(URL, Username, Password string) AuthResponse` - authenticate with email/password
* `OAuth2Token(Token string) AuthResponse` - authenticate with an OAuth2 id_token (see [OAuth2](#oauth2) below)
* `GetRobots(URL string, Auth AuthResponse) []Robot` - list the robots linked to the account
* `GetRobotState(Auth AuthResponse, rob Robot) RobotState` - fetch the current state of a robot

The method names should give you an idea what the specific action will cause. Still this is not all, but that's what is available for the moment.

## Logging
The library logs internally via `log/slog`. By default logging is silent (discarded). To receive log output, inject your own logger:

```go
NeatoBotLib.SetLogger(slog.New(slog.NewTextHandler(os.Stderr, nil)))
```

Passing `nil` resets logging back to silent.

## State & Action
`RobotState` carries the robot's status as the typed `State` and `Action` fields, both of which implement `String()` for human-readable output (e.g. `fmt.Println(state.State)` prints `Busy` instead of a raw number). Available `State` values: `Invalid`, `Idle`, `Busy`, `Paused`, `Error`. Available `Action` values include `HOUSE_CLEANING`, `SPOT_CLEANING`, `MANUAL_CLEANING`, `DOCKING`, and others covering updates, map creation and exploration - see `NeatoBotLib/NeatoBotLib.go` for the full list.

## OAuth2
Make a token request using the following curl command:

```
curl -X "POST" "https://mykobold.eu.auth0.com/passwordless/start" \
     -H 'Content-Type: application/json' \
     -d $'{
  "send": "code",
  "email": "ENTER_YOUR_EMAIL_HERE",
  "client_id": "KY4YbVAvtgB7lp8vIbWQ7zLk3hssZlhR",
  "connection": "email"
}'
```

After receiving the OTP:
```
curl -X "POST" "https://mykobold.eu.auth0.com/oauth/token" \
     -H 'Content-Type: application/json' \
     -d $'{
  "prompt": "login",
  "grant_type": "http://auth0.com/oauth/grant-type/passwordless/otp",
  "scope": "openid email profile read:current_user",
  "locale": "en",
  "otp": "ENTER_OTP_HERE",
  "source": "vorwerk_auth0",
  "platform": "ios",
  "audience": "https://mykobold.eu.auth0.com/userinfo",
  "username": "ENTER_YOUR_EMAIL_HERE",
  "client_id": "KY4YbVAvtgB7lp8vIbWQ7zLk3hssZlhR",
  "realm": "email",
  "country_code": "DE"
}'
```

From the output, the id_token value is the token you need. Pass it to the library like this:

```go
auth := NeatoBotLib.OAuth2Token(idToken)
```

(OAuth OTP original from https://github.com/nicoh88/node-kobold/)

## License
BSD 3-Clause, see [LICENSE](LICENSE).
