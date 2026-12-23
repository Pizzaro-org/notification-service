package notifications

import (
	"encoding/json"
	"io"
	"net/http"
	"net/mail"
	"regexp"
	"strings"

	"github.com/Pizzaro-org/notification-service/internal/mailer"
)

var otp = regexp.MustCompile("^[0-9]{6}$")

func Register(mux *http.ServeMux, sender *mailer.Client) {
	mux.HandleFunc("POST /api/notifications/otp", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Email, Code string }
		d := json.NewDecoder(r.Body)
		d.DisallowUnknownFields()
		if d.Decode(&in) != nil || d.Decode(new(any)) != io.EOF || !otp.MatchString(in.Code) {
			w.WriteHeader(400)
			return
		}
		addr, err := mail.ParseAddress(in.Email)
		if err != nil || addr.Address != in.Email || len(in.Email) > 254 || strings.ContainsAny(in.Email, "\r\n<>") {
			w.WriteHeader(400)
			return
		}
		if err := sender.SendOTP(r.Context(), in.Email, in.Code); err != nil {
			w.WriteHeader(502)
			return
		}
		w.WriteHeader(204)
	})
}
