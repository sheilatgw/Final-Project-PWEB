package main

import (
	"net/http"
	"os"
	"strconv"

	"github.com/gorilla/sessions"
)

const sessionCookieName = "seph0ra_session"

var sessionStore *sessions.CookieStore

func setSessionCookie(w http.ResponseWriter, r *http.Request, userID uint) error {
	session, err := sessionStore.Get(r, sessionCookieName)
	if err != nil {
		return err
	}

	session.Values["user_id"] = strconv.FormatUint(uint64(userID), 10)

	session.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   86400,
		HttpOnly: true,
		Secure:   os.Getenv("COOKIE_SECURE") == "true",
		SameSite: http.SameSiteLaxMode,
	}

	return session.Save(r, w)
}

func getSessionUserID(r *http.Request) (uint, bool) {
	session, err := sessionStore.Get(r, sessionCookieName)
	if err != nil {
		return 0, false
	}

	value, ok := session.Values["user_id"].(string)
	if !ok {
		return 0, false
	}

	id, err := strconv.ParseUint(value, 10, 32)
	if err != nil {
		return 0, false
	}

	return uint(id), true
}

func clearSessionCookie(w http.ResponseWriter, r *http.Request) error {
    session, err := sessionStore.Get(r, sessionCookieName)
    if err != nil {
        return err
    }

    session.Options = &sessions.Options{
        Path:     "/",
        MaxAge:   -1,
        HttpOnly: true,
        Secure:   os.Getenv("COOKIE_SECURE") == "true",
        SameSite: http.SameSiteLaxMode,
    }

    delete(session.Values, "user_id")

    return session.Save(r, w)
}
