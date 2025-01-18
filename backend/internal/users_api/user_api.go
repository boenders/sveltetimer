package usersapi

import (
  "github.com/gofiber/fiber/v2"
)

func New(r fiber.Router) userApi {
  userApi := userApi{}
  r.Get("/", userApi.getUser)
  r.Patch("/", userApi.getUser)
  return userApi
}

type userApi struct {
  
}

func (userApi) getUser(c *fiber.Ctx) error {
  return c.SendString("No user found")
}

func (userApi) modifyUser(c *fiber.Ctx) error {
  return c.SendString("No user found")
}
