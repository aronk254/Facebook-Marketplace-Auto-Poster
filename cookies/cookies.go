// Package cookies holds the Facebook session cookies used to authenticate.
//
// The values are read from environment variables and must NEVER be committed
// to the repository. Copy .env.example to .env, fill in your own values and
// export them before running: set -a; source .env; set +a; go run main.go
package cookies

import "os"

var (
	C_user   = os.Getenv("FB_C_USER")
	Datr     = os.Getenv("FB_DATR")
	Fr       = os.Getenv("FB_FR")
	Presence = os.Getenv("FB_PRESENCE")
	Sb       = os.Getenv("FB_SB")
	Wd       = os.Getenv("FB_WD")
	Xs       = os.Getenv("FB_XS")
)
