package handlers

import (
	"fmt"
	"net/http"
	"time"

	"github.com/Dilvi/Mirea-TIP/practises/pr2/utils"
)

func Home(w http.ResponseWriter, r *http.Request) { fmt.Fprintln(w, "Hello, Go project structure!") }
func Ping(w http.ResponseWriter, r *http.Request) {
	utils.JSON(w, 200, map[string]string{"status": "ok", "time": time.Now().UTC().Format(time.RFC3339)})
}
func Fail(w http.ResponseWriter, r *http.Request) { utils.WriteErr(w, 400, "bad_request_example") }
