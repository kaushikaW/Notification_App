package auth

import (
	"context"
	"net/http"
	"strings"
	"log"
)

// contextKey is a custom type used for context keys.
//
// Using a custom type prevents collisions with other packages
// that may store values in the request context.
type contextKey string


// UserContextKey is the key used to store authenticated user claims
// inside the request context.
//
// Handlers and services can retrieve authenticated user information
// after the JWT middleware successfully validates the token.
const UserContextKey contextKey = "user"


// JWTMiddleware validates JWT access tokens before allowing requests
// to reach protected endpoints.
//
// Responsibilities:
//   - Extract JWT token from Authorization header
//   - Validate token signature and expiration
//   - Extract user claims
//   - Attach authenticated user information to request context
//
// If validation fails, the request is rejected with HTTP 401 Unauthorized.
//
// The middleware follows a stateless authentication approach where
// user identity is carried inside the JWT instead of requiring a
// database lookup or communication with the Auth Service on every request.
func JWTMiddleware(secret string) func(http.Handler) http.Handler {

	return func(next http.Handler) http.Handler {

		return http.HandlerFunc(func(
			w http.ResponseWriter,
			r *http.Request,
		) {

			// The client must provide the JWT using the standard
			// Authorization header format:
			//
			// Authorization: Bearer <token>
			authHeader := r.Header.Get("Authorization")


			if authHeader == "" {

				http.Error(
					w,
					"missing authorization header",
					http.StatusUnauthorized,
				)

				return
			}


			// Remove the "Bearer " prefix to extract the raw JWT token.
			//
			// Example:
			// Bearer eyJhbGciOiJIUzI1...
			//
			// becomes:
			// eyJhbGciOiJIUzI1...
			tokenString :=
				strings.TrimPrefix(

					authHeader,
					"Bearer ",
				)

			log.Println("Received token:", tokenString)


			// Validate token signature, expiration and claims.
			//
			// The secret must match the secret/key used by the
			// Auth Service when generating JWT tokens.
			claims, err := ValidateToken(
				tokenString,
				secret,
			)


			if err != nil {

				http.Error(
					w,
					"invalid token",
					http.StatusUnauthorized,
				)

				return
			}


			// Store authenticated user information in request context.
			//
			// Downstream handlers can access user identity without
			// parsing the JWT again.
			ctx := context.WithValue(
				r.Context(),
				UserContextKey,
				claims,
			)


			// Continue request processing with the updated context.
			next.ServeHTTP(
				w,
				r.WithContext(ctx),
			)

		})

	}

}