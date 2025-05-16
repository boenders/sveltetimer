package usersapi

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/gofiber/fiber/v2"
	svix "github.com/svix/svix-webhooks/go"
)

func NewWebhooksApi(r fiber.Router, repository verifiableUserRepository) userWebhooksApi {
	webhookSecret, envFound := os.LookupEnv("WEBHOOK_KEY")
	if !envFound {
		log.Fatalln("Could not ifnd environment varaible containing clerk webhook secret")
		os.Exit(-1)
	}
	userWebhooksApi := userWebhooksApi{repository, webhookSecret}
	r.Post("/user-event", userWebhooksApi.userEvent)
	return userWebhooksApi
}

type userWebhooksApi struct {
	repository    verifiableUserRepository
	webhookSecret string
}

func (u userWebhooksApi) userEvent(c *fiber.Ctx) error {
	headers := http.Header{}
	headers.Set("svix-id", string(c.Request().Header.Peek("svix-id")))
	headers.Set("svix-timestamp", string(c.Request().Header.Peek("svix-timestamp")))
	headers.Set("svix-signature", string(c.Request().Header.Peek("svix-signature")))
	payload := c.Request().Body()

	wh, err := svix.NewWebhook(u.webhookSecret)
	if err != nil {
		log.Println("received error during webhook check creation", err, c.Request())
		return err
	}

	err = wh.Verify(payload, headers)
	if err != nil {
		log.Println("received error during validation", err, c.Request())
		return err
	}

	body := webhookResponse{}
	if err := c.BodyParser(&body); err != nil {
		log.Println("Could not parse webhook body", body, err)
		return err
	}
	log.Println("successfully validated and parsed webhook data,", body)

	if body.EventType == "user.created" {
		err = u.repository.verifyUser(c.Context(), body.Data.Id)

		if err != nil {
			log.Println("Could not verify user in the database", err)
			return err
		}
	}

	return nil
}

type verifiableUserRepository interface {
	verifyUser(ctx context.Context, userid string) error
}

type webhookResponse struct {
	Data struct {
		Id string `json:"id"`
	} `json:"data"`
	EventType string `json:"type"`
}
