package usersapi

import (
	"context"
	"log"

	"github.com/boeders/svelte-timer-backend/ent"

	"github.com/clerk/clerk-sdk-go/v2"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func New(r fiber.Router, repository userRepository) usersApi {
	userApi := usersApi{repository}
	r.Post("/", userApi.createUser)
	r.Get("/:userid", userApi.getUser)
	r.Patch("/:userid", userApi.modifyUser)
	r.Delete("/:userid", userApi.deleteUser)
	return userApi
}

type usersApi struct {
	repository userRepository
}

func (u usersApi) createUser(c *fiber.Ctx) error {
	user := userModel{}
	if err := c.BodyParser(&user); err != nil {
		log.Println("Could not parse user", user, err)
		return err
	}

	userEntity, err := u.repository.createUser(c.Context(), user)
	if err != nil {
		log.Println("Could not create net user", user, err)
	}
	return c.Status(201).JSON(userEntity)
}

func (u usersApi) getUser(c *fiber.Ctx) error {
	_, ok := clerk.SessionClaimsFromContext(c.Context())
	log.Printf("Current clerk context %v\n", ok)

	userid, err := uuid.Parse(c.Params("userid"))
	if err != nil {
		log.Println("Could not parse userid to uuid", c.Params("userid"), err)
		return err
	}
	user, err := u.repository.getUser(c.Context(), userid)
	if err != nil {
		log.Println("Could not retrieve user by id", userid, err)
		return err
	}
	return c.Status(200).JSON(user)
}

func (u usersApi) modifyUser(c *fiber.Ctx) error {
	userid, err := uuid.Parse(c.Params("userid"))
	if err != nil {
		log.Println("Could not parse userid to uuid", c.Params("userid"), err)
		return err
	}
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
	userid, err := uuid.Parse(c.Params("userid"))
	if err != nil {
		log.Println("Could not parse userid to uuid", c.Params("userid"), err)
		return err
	}
	if err = u.repository.deleteUser(c.Context(), userid); err != nil {
		log.Println("Could not delete user", userid, err)
		return err
	}
	return c.SendStatus(200)
}

type userRepository interface {
	createUser(ctx context.Context, user userModel) (*ent.User, error)
	getUser(ctx context.Context, userid uuid.UUID) (*ent.User, error)
	modifyUser(ctx context.Context, user userModel) (*ent.User, error)
	deleteUser(ctx context.Context, userid uuid.UUID) error
}

type userModel struct {
	ID            uuid.UUID
	Worktime      string
	Breaktime     string
	Workdays      int
	AnonymousUser bool
}
