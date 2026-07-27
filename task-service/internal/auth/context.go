package auth

import (
	"context"
)


func GetClaims(ctx context.Context) (*Claims, bool) {

	claims, ok := ctx.Value(UserContextKey).(*Claims)

	return claims, ok
}