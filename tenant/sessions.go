package tenant

import (
	"go.laravel.com/auth"
	"go.laravel.com/session"
	"go.laravel.com/web"

	"app/models"
)

const versionKey = "session_version"

// StartSession ties the session to the user's current session version.
func StartSession(r *web.Request, user *models.User) {
	r.Session().Put(versionKey, user.SessionVersion)
}

// EndRevokedSessions signs out a session started before the user's sessions
// were last ended.
type EndRevokedSessions struct{}

func (EndRevokedSessions) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil || !r.Session().Has(session.UserIDKey) {
		return next(r)
	}

	if version, ok := r.Session().Value[int64](versionKey); ok && version == user.SessionVersion {
		return next(r)
	}

	if err := auth.LogoutCurrentDevice(r); err != nil {
		return web.Fail(err)
	}

	return next(r)
}
