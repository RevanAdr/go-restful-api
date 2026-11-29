package httpx

import (
	"encoding/json"
	"net/http"
)

func ShouldBinJson(r *http.Request, dst any) error {
	d := json.NewDecoder(r.Body)
	err := d.Decode(dst)
	return err
}
