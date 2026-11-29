package reqctx

import "context"

type key string

const (
	requestIDKey key = "request_id"
	userKey      key = "auth_user"
)

// User is the authenticated identity carried by a request context.
type User struct {
	ID                 int64
	Username           string
	FamilyID           string
	AccessTokenHash    string
	MustChangePassword bool
}

func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, requestIDKey, requestID)
}

func RequestID(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if v, ok := ctx.Value(requestIDKey).(string); ok {
		return v
	}
	return ""
}

func WithUser(ctx context.Context, user *User) context.Context {
	return context.WithValue(ctx, userKey, user)
}

func UserFrom(ctx context.Context) (*User, bool) {
	if ctx == nil {
		return nil, false
	}
	user, ok := ctx.Value(userKey).(*User)
	return user, ok
}
