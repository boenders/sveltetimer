package usersapi

import (
	"context"
	"log"
	"time"

	"github.com/boeders/svelte-timer-backend/ent"
	"github.com/boeders/svelte-timer-backend/internal/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

func New(r fiber.Router, repository userRepository) usersApi {
	userApi := usersApi{repository}
	// Attach routes with default rate limiting.
	r.Get("/:userid", userApi.getUser)
	r.Patch("/:userid", userApi.modifyUser)
	r.Delete("/:userid", userApi.deleteUser)

	// Attach routes with stricter rate limiting.
	r.Post(
		"/",
		limiter.New(
			limiter.Config{
				Max:        5,
				Expiration: 1 * time.Minute,
			},
		),
		limiter.New(
			limiter.Config{
				Max:        30,
				Expiration: 12 * time.Hour,
			},
		),
		userApi.createUser,
	)
	return userApi
}

type usersApi struct {
	repository userRepository
}

func (u usersApi) createUser(c *fiber.Ctx) error {
	type newUser struct {
		ID string
	}
	user := newUser{}
	if err := c.BodyParser(&user); err != nil {
		log.Println("Could not parse user", user, err)
		return err
	}

	userEntity, err := u.repository.createUser(c.Context(), user.ID)
	if err != nil {
		log.Println("Could not create net user", user, err)
	}
	return c.Status(201).JSON(userEntity)
}

func (u usersApi) getUser(c *fiber.Ctx) error {
	valid, err := utils.ValidateSession(c)
	if !valid {
		return err
	}

	userid := c.Params("userid")
	user, err := u.repository.getUser(c.Context(), userid)
	if err != nil {
		log.Println("Could not retrieve user by id", userid, err)
		return err
	}
	return c.Status(200).JSON(user)
}

func (u usersApi) modifyUser(c *fiber.Ctx) error {
	valid, err := utils.ValidateSession(c)
	if !valid {
		return err
	}

	userid := c.Params("userid")
	user := userModel{}
	if err := c.BodyParser(&user); err != nil {
		log.Println("Could not parse user", userid, err)
		return err
	}
	user.ID = userid
	userEntity, err := u.repository.modifyUser(c.Context(), user)
	if err != nil {
		log.Println("Could not modify user by id", user, err)
		return err
	}
	return c.Status(200).JSON(userEntity)
}

func (u usersApi) deleteUser(c *fiber.Ctx) error {
	valid, err := utils.ValidateSession(c)
	if !valid {
		return err
	}

	userid := c.Params("userid")
	if err := u.repository.deleteUser(c.Context(), userid); err != nil {
		log.Println("Could not delete user", userid, err)
		return err
	}
	return c.SendStatus(200)
}

type userRepository interface {
	createUser(ctx context.Context, userid string) (*ent.User, error)
	getUser(ctx context.Context, userid string) (*ent.User, error)
	modifyUser(ctx context.Context, user userModel) (*ent.User, error)
	deleteUser(ctx context.Context, userid string) error
}

type userModel struct {
	ID            string
	Worktime      int
	Breaktime     int
	Workdays      int
	AnonymousUser bool
}
