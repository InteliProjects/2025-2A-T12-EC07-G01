package middleware

import (
	"net/http"
	"strings"

	"github.com/clerk/clerk-sdk-go/v2/jwks"
	"github.com/clerk/clerk-sdk-go/v2/jwt"
	"github.com/clerk/clerk-sdk-go/v2/user"
	"github.com/gin-gonic/gin"
)

// getSessionToken retrieves the session token from either the Authorization header
// or the __session cookie, depending on the request type
func getSessionToken(c *gin.Context) string {
	// First try to get the token from the Authorization header (cross-origin)
	authHeader := c.GetHeader("Authorization")
	if authHeader != "" {
		return strings.TrimPrefix(authHeader, "Bearer ")
	}

	// If not found in header, try to get from __session cookie (same-origin)
	cookie, err := c.Cookie("__session")
	if err != nil {
		return ""
	}
	return cookie
}

func ProtectedRoute(jwksClient *jwks.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the session JWT from the Authorization header or __session cookie
		sessionToken := getSessionToken(c)
		if sessionToken == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"access": "unauthorized"})
			c.Abort()
			return
		}

		// Decode the session JWT to find the key ID
		unsafeClaims, err := jwt.Decode(c.Request.Context(), &jwt.DecodeParams{
			Token: sessionToken,
		})
		if err != nil {
			// handle the error
			c.JSON(http.StatusUnauthorized, gin.H{"access": "unauthorized"})
			c.Abort()
			return
		}

		// Fetch the JSON Web Key
		jwk, err := jwt.GetJSONWebKey(c.Request.Context(), &jwt.GetJSONWebKeyParams{
			KeyID:      unsafeClaims.KeyID,
			JWKSClient: jwksClient,
		})
		if err != nil {
			// handle the error
			c.JSON(http.StatusUnauthorized, gin.H{"access": "unauthorized"})
			c.Abort()
			return
		}

		// Verify the session
		claims, err := jwt.Verify(c.Request.Context(), &jwt.VerifyParams{
			Token: sessionToken,
			JWK:   jwk,
		})
		if err != nil {
			// handle the error
			c.JSON(http.StatusUnauthorized, gin.H{"access": "unauthorized"})
			c.Abort()
			return
		}

		usr, err := user.Get(c.Request.Context(), claims.Subject)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get user"})
			c.Abort()
			return
		}

		c.Set("user_id", usr.ID)
		c.Set("user_banned", usr.Banned)
		c.Next()
	}
}
