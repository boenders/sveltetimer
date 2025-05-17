package utils

import (
	"log"

	"github.com/clerk/clerk-sdk-go/v2"
	"github.com/gofiber/fiber/v2"
)

func ValidateSession(c *fiber.Ctx) (bool, error) {
	session, ok := clerk.SessionClaimsFromContext(c.Context())
	userid := c.Params("userid")
	if !ok || session.Subject != userid {
		if ok {
			log.Printf("Unauthorized access to user %v, session.Subject: %v\n", userid, session.Subject)
		} else {
			log.Printf("No session found for user %v", userid)
		}
		return false, c.SendStatus(401)
	}
	return true, nil
}
