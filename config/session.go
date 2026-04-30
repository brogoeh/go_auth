package config

import (
	"github.com/gorilla/sessions"
)

const SESSION_ID = "session_id"

var Store = sessions.NewCookieStore([]byte("afdfjuguwfq3fe36fsbjkkjsd"))
